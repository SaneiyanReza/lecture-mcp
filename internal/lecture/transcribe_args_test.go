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
