package lecture

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed transcribe.py
var transcribeScript []byte

func transcribe(ctx context.Context, dir, audio string, o Options) ([]Segment, error) {
	if audio == "" {
		return nil, fmt.Errorf("no audio to transcribe")
	}
	if !filepath.IsLocal(filepath.FromSlash(audio)) || filepath.Ext(audio) != ".wav" {
		return nil, fmt.Errorf("invalid lecture audio path")
	}
	lock := filepath.Join(dir, ".transcribing")
	lf, e := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, fmt.Errorf("lecture transcription is already running or locked")
	}
	lf.Close()
	defer os.Remove(lock)
	runner := o.Transcriber
	if runner == "" {
		runner = "uv"
	}
	exe, e := exec.LookPath(runner)
	if e != nil {
		return nil, fmt.Errorf("uv is required for local transcription")
	}
	script := filepath.Join(dir, "transcribe.py")
	if e = os.WriteFile(script, transcribeScript, 0600); e != nil {
		return nil, e
	}
	defer os.Remove(script)
	output := filepath.Join(dir, "transcript.json")
	lang := o.Language
	if lang == "" {
		lang = "auto"
	}
	model := o.Model
	if model == "" {
		model = "small"
	}
	if e = validateModel(model); e != nil {
		return nil, e
	}
	cmd := exec.CommandContext(ctx, exe, "run", "--python", "3.12", "--with", "faster-whisper==1.2.1", "python", script, filepath.Join(dir, audio), output, lang, model)
	log, e := os.OpenFile(filepath.Join(dir, "transcription.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	if e = cmd.Run(); e != nil {
		return nil, fmt.Errorf("local transcription failed; see transcription.log")
	}
	b, e := os.ReadFile(output)
	if e != nil {
		return nil, e
	}
	var result []Segment
	if e = json.Unmarshal(b, &result); e != nil {
		return nil, e
	}
	return result, nil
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
