package lecture

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed transcribe.py
var transcribeScript []byte

// Acquire before changing focus, partial files, or stage. Hold until the manifest is committed.
func acquireTranscriptionLock(dir string) (func(), error) {
	// Older versions used a create-exclusive marker with no kernel lock. Do not
	// guess that an old instance is dead while it might still be writing.
	if _, err := os.Lstat(filepath.Join(dir, ".transcribing")); err == nil {
		return nil, fmt.Errorf("legacy transcription marker exists; verify the old process has stopped before removing the legacy marker")
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	unlock, err := lockArtifact(dir, ".transcribing.lock")
	if err != nil {
		return nil, fmt.Errorf("lecture transcription is already running or locked: %w", err)
	}
	return unlock, nil
}

func transcribe(ctx context.Context, dir, audio string, o Options) ([]Segment, error) {
	if audio == "" {
		return nil, fmt.Errorf("no audio to transcribe")
	}
	if !filepath.IsLocal(filepath.FromSlash(audio)) || filepath.Ext(audio) != ".wav" {
		return nil, fmt.Errorf("invalid lecture audio path")
	}
	engine, e := o.ASR.Select(o.Language)
	if e != nil {
		return nil, e
	}
	var exe string
	var script string
	if engine == "external" {
		exe, e = o.ASR.executable()
		if e != nil {
			return nil, e
		}
	} else {
		runner := o.Transcriber
		if o.ASR.WhisperPython != "" {
			if !filepath.IsAbs(o.ASR.WhisperPython) {
				return nil, fmt.Errorf("--whisper-python must be an absolute existing interpreter path")
			}
			runner = o.ASR.WhisperPython
		} else if runner == "" {
			runner = "uv"
		}
		exe, e = exec.LookPath(runner)
		if e != nil {
			if o.ASR.WhisperPython != "" {
				return nil, fmt.Errorf("configured Whisper Python unavailable")
			}
			return nil, fmt.Errorf("uv is required for local Whisper transcription")
		}

	}
	// An isolated result path prevents a runner that exits without output from reusing stale JSON.
	attempt, e := os.MkdirTemp(dir, ".asr-attempt-")
	if e != nil {
		return nil, e
	}
	// A killed parent must not let an orphaned runner write into a later attempt.
	// Only the active attempt's relative name is published; its output and progress remain isolated.
	pointer := filepath.Join(dir, "asr-active.json")
	b, _ := json.Marshal(filepath.Base(attempt))
	if e = writePrivateAtomic(pointer, b); e != nil {
		_ = os.RemoveAll(attempt)
		return nil, e
	}
	partial := filepath.Join(attempt, "transcript.partial.json")
	progress := filepath.Join(attempt, "transcript.json.progress")
	output := filepath.Join(attempt, "transcript.json")
	success := false
	defer func() {
		// Retain a failed but usable checkpoint for partial evidence. In other cases
		// remove the pointer and temporary files; a killed process leaves an isolated directory.
		if info, err := os.Stat(partial); success || err != nil || !info.Mode().IsRegular() || info.Size() > 64<<20 {
			_ = os.Remove(pointer)
			_ = os.RemoveAll(attempt)
		}
	}()
	_ = os.Remove(filepath.Join(dir, "transcript.partial.json"))
	_ = os.Remove(filepath.Join(dir, "transcript.json.progress"))
	lang := o.Language
	if lang == "" {
		lang = "auto"
	}
	audioPath, e := filepath.Abs(filepath.Join(dir, audio))
	if e != nil {
		return nil, e
	}
	// Independent runner receives only explicitly scoped local paths, not a shell command.
	var args []string
	var duration int64
	if engine == "external" {
		duration, e = waveDurationMS(audioPath)
		if e != nil {
			return nil, fmt.Errorf("external ASR requires valid canonical audio")
		}
		output, e = filepath.Abs(output)
		if e != nil {
			return nil, e
		}
		partial, e = filepath.Abs(partial)
		if e != nil {
			return nil, e
		}
		progress, e = filepath.Abs(progress)
		if e != nil {
			return nil, e
		}
		args = o.ASR.args(audioPath, output, partial, progress, lang)
	} else {
		model := o.Model
		if model == "" {
			model = "small"
		}
		if e = validateModel(model); e != nil {
			return nil, e
		}
		script = filepath.Join(attempt, "transcribe.py")
		if e = os.WriteFile(script, transcribeScript, 0600); e != nil {
			return nil, e
		}
		args = whisperInvocation(o.ASR, model, script, audioPath, output, lang, os.Getenv)
		args = append(args, "--partial-path", partial, "--progress-path", progress)
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	if engine == "external" {
		cmd.Env = externalEnv(os.Environ())
		cmd.Dir = attempt
	} else {
		cmd.Env = whisperEnv(os.Environ(), o.ASR.Offline)
	}
	log, e := os.OpenFile(filepath.Join(dir, "transcription.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	if e = cmd.Run(); e != nil {
		return nil, fmt.Errorf("local %s transcription failed; see transcription.log", engine)
	}
	info, e := os.Stat(output)
	if e != nil || !info.Mode().IsRegular() || info.Size() > 64<<20 {
		return nil, fmt.Errorf("ASR result missing or exceeds 64 MiB")
	}
	b, e = readPrivateFile(output)
	if e != nil {
		return nil, e
	}
	var result []Segment
	if !strings.HasPrefix(strings.TrimSpace(string(b)), "[") {
		return nil, fmt.Errorf("ASR result must be an array of segments")
	}
	if e = json.Unmarshal(b, &result); e != nil {
		return nil, e
	}
	if engine == "external" {
		if e = validateSegments(result, duration); e != nil {
			return nil, e
		}
	}
	if len(result) > 0 {
		if e = writePrivateAtomic(filepath.Join(dir, "transcript.json"), b); e != nil {
			return nil, e
		}
	}
	success = true
	return result, nil
}

func whisperInvocation(config ASRConfig, model, script, audio, output, lang string, lookup func(string) string) []string {
	if config.WhisperPython != "" {
		return []string{script, audio, output, lang, model}
	}
	args := transcriberArgs(model, script, audio, output, lang, lookup)
	if config.Offline {
		args = append([]string{"run", "--offline"}, args[1:]...)
	}
	return args
}
func whisperEnv(base []string, offline bool) []string {
	result := append([]string{}, base...)
	result = append(result, "HF_HUB_DISABLE_TELEMETRY=1", "DO_NOT_TRACK=1")
	if offline {
		result = append(result, "UV_OFFLINE=1", "HF_HUB_OFFLINE=1", "TRANSFORMERS_OFFLINE=1")
	}
	return result
}

func transcriberArgs(model, script, audio, output, lang string, lookup func(string) string) []string {
	args := []string{"run", "--python", "3.12", "--with", "faster-whisper==1.2.1"}
	// A first-time model download through a SOCKS proxy requires HTTPX's optional socksio dependency.
	// Never force a network dependency for an already verified local model directory.
	if !filepath.IsAbs(model) {
		for _, key := range []string{"ALL_PROXY", "all_proxy", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
			u, e := url.Parse(lookup(key))
			if e == nil && strings.HasPrefix(strings.ToLower(u.Scheme), "socks") {
				args = append(args, "--with", "socksio==1.0.0")
				break
			}
		}
	}
	return append(args, "python", script, audio, output, lang, model)
}
func validateModel(model string) error {
	switch model {
	case "tiny", "base", "small", "medium", "large-v3", "turbo":
		return nil
	}
	if !filepath.IsAbs(model) {
		return fmt.Errorf("use a supported Whisper model name or an absolute local model directory")
	}
	for _, name := range []string{"config.json", "model.bin", "tokenizer.json", "vocabulary.txt"} {
		info, e := os.Stat(filepath.Join(model, name))
		if e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("incomplete local Whisper model directory: missing %s", name)
		}
	}
	return nil
}
