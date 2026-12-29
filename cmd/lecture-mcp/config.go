package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Generate a copy-paste configuration, without writing or merging any client settings.
func configText(client, executable, data, ffmpeg, uv, model, engine, runner, externalModel, whisperPython, runnerScript string, offline bool, preferExternal ...bool) (string, error) {
	if !filepath.IsAbs(executable) || !filepath.IsAbs(data) {
		return "", fmt.Errorf("executable and data directory must be absolute paths")
	}
	for _, p := range []string{runner, externalModel, whisperPython, runnerScript} {
		if p != "" && !filepath.IsAbs(p) {
			return "", fmt.Errorf("ASR executable/model paths must be absolute")
		}
	}
	if engine != "auto" && engine != "whisper" && engine != "external" && engine != "tinyasr" {
		return "", fmt.Errorf("asr-engine must be auto, tinyasr, whisper, or external")
	}
	if (engine == "external" || engine == "tinyasr") && runner == "" {
		return "", fmt.Errorf("external engine needs --asr-runner")
	}
	if engine == "tinyasr" && (len(preferExternal) == 0 || !preferExternal[0] || runnerScript == "") {
		return "", fmt.Errorf("tinyasr engine requires configured multilingual profile")
	}
	if runnerScript != "" && runner == "" {
		return "", fmt.Errorf("--asr-runner-script needs --asr-runner")
	}
	if externalModel != "" && runner == "" {
		return "", fmt.Errorf("--asr-model needs --asr-runner")
	}
	args := []string{"serve", "--data-dir", data}
	for _, v := range [][2]string{{"--ffmpeg", ffmpeg}, {"--uv", uv}, {"--model", model}, {"--asr-engine", engine}, {"--asr-runner", runner}, {"--asr-model", externalModel}, {"--whisper-python", whisperPython}, {"--asr-runner-script", runnerScript}} {
		if v[1] != "" {
			args = append(args, v[0], v[1])
		}
	}
	if len(preferExternal) > 0 && preferExternal[0] {
		if runner == "" || runnerScript == "" {
			return "", fmt.Errorf("multilingual auto requires configured runner/script")
		}
		args = append(args, "--prefer-external-auto")
	}
	if offline {
		args = append(args, "--asr-offline")
	}
	type entry struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	switch strings.ToLower(client) {
	case "cursor", "claude":
		b, e := json.MarshalIndent(map[string]any{"mcpServers": map[string]entry{"lecture-mcp": {executable, args}}}, "", "  ")
		return string(b) + "\n", e
	case "codex":
		// JSON basic-string escapes are compatible with TOML for argument paths.
		quote := func(v string) string { b, _ := json.Marshal(v); return string(b) }
		vals := make([]string, len(args))
		for i, v := range args {
			vals[i] = quote(v)
		}
		return "[mcp_servers.lecture-mcp]\ncommand = " + quote(executable) + "\nargs = [" + strings.Join(vals, ", ") + "]\n", nil
	default:
		return "", fmt.Errorf("client must be cursor, codex, or claude")
	}
}
func currentExecutable() (string, error) {
	p, e := os.Executable()
	if e != nil {
		return "", e
	}
	return filepath.Abs(p)
}
