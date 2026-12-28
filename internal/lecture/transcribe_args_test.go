package lecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTranscriberSOCKSDependencyOnlyWhenNeeded(t *testing.T) {
	look := func(k string) string {
		if k == "HTTPS_PROXY" {
			return "socks5://localhost:8080"
		}
		return ""
	}
	args := transcriberArgs("turbo", "script", "lecture.wav", "out", "fa", look)
	if !strings.Contains(strings.Join(args, " "), "socksio==1.0.0") {
		t.Fatalf("SOCKS dependency absent: %v", args)
	}
	if strings.Contains(strings.Join(args, " "), "localhost") {
		t.Fatal("proxy details were exposed as args")
	}
	local := transcriberArgs(filepath.Join(t.TempDir(), "model"), "script", "lecture.wav", "out", "fa", look)
	if strings.Contains(strings.Join(local, " "), "socksio") {
		t.Fatal("unnecessary SOCKS dependency for local model")
	}
	direct := transcriberArgs("small", "script", "lecture.wav", "out", "fa", func(string) string { return "" })
	if strings.Contains(strings.Join(direct, " "), "socksio") {
		t.Fatal("unnecessary SOCKS dependency for direct network")
	}
}

func TestWhisperOfflineAndExistingPython(t *testing.T) {
	cfg := ASRConfig{Offline: true}
	args := whisperInvocation(cfg, "small", "script.py", "in.wav", "out.json", "fa", func(string) string { return "" })
	if len(args) < 2 || args[0] != "run" || args[1] != "--offline" {
		t.Fatal("uv offline flag absent", args)
	}
	env := strings.Join(whisperEnv(nil, true), " ")
	for _, v := range []string{"HF_HUB_OFFLINE=1", "UV_OFFLINE=1", "TRANSFORMERS_OFFLINE=1"} {
		if !strings.Contains(env, v) {
			t.Fatal(v)
		}
	}
	cfg.WhisperPython = filepath.Join(t.TempDir(), "python")
	args = whisperInvocation(cfg, "small", "script.py", "in.wav", "out.json", "fa", func(string) string { return "" })
	if len(args) != 5 || args[0] != "script.py" || strings.Contains(strings.Join(args, " "), "--with") {
		t.Fatal("existing interpreter should not provision", args)
	}
}
