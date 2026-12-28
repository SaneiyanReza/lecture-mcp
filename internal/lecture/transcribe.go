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
	lock := filepath.Join(dir, ".transcribing")
	f, e := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, fmt.Errorf("lecture transcription is already running or locked")
	}
	if e = f.Close(); e != nil {
		_ = os.Remove(lock)
		return nil, e
	}
	return func() { _ = os.Remove(lock) }, nil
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
		if runner == "" {
			runner = "uv"
		}
		exe, e = exec.LookPath(runner)
		if e != nil {
			return nil, fmt.Errorf("uv is required for local Whisper transcription")
		}
		script = filepath.Join(dir, "transcribe.py")
		if e = os.WriteFile(script, transcribeScript, 0600); e != nil {
			return nil, e
		}
		defer os.Remove(script)
	}
	// An isolated result path prevents a runner that exits without output from reusing stale JSON.
	attempt, e := os.MkdirTemp(dir, ".asr-attempt-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(attempt)
	output := filepath.Join(attempt, "transcript.json")
	partial := filepath.Join(dir, "transcript.partial.json")
	progress := filepath.Join(dir, "transcript.json.progress")
	_ = os.Remove(partial)
	_ = os.Remove(progress)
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
		args = transcriberArgs(model, script, audioPath, output, lang, os.Getenv)
		args = append(args, "--partial-path", partial, "--progress-path", progress)
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	if engine == "external" {
		cmd.Env = externalEnv(os.Environ())
		cmd.Dir = attempt
	} else {
		cmd.Env = append(os.Environ(), "HF_HUB_DISABLE_TELEMETRY=1", "DO_NOT_TRACK=1")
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
	b, e := os.ReadFile(output)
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
	return result, nil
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
