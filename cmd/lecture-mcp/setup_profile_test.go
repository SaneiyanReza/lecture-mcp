package main

import (
	"github.com/SaneiyanReza/lecture-mcp/internal/lecture"
	"os"
	"path/filepath"
	"testing"
)

func TestSetupProfileAbsentAndCorrupt(t *testing.T) {
	data := t.TempDir()
	base := lecture.ASRConfig{Engine: "auto", Offline: true}
	c, found, e := configuredSetupASR(data, "no-node-required", base)
	if e != nil || found || c.Runner != "" || !c.Offline {
		t.Fatalf("absent setup: %+v %v %v", c, found, e)
	}
	if _, _, e = configuredSetupASR(data, "node", lecture.ASRConfig{Engine: "external"}); e == nil {
		t.Fatal("explicit external accepted missing setup")
	}
	dir := filepath.Join(data, "engines", "tinyasr-fa-v10")
	os.MkdirAll(dir, 0700)
	os.WriteFile(filepath.Join(dir, "runner.cjs"), []byte("corrupt"), 0600)
	if _, _, e = configuredSetupASR(data, "node", base); e == nil {
		t.Fatal("corrupt setup accepted")
	}
	if _, found, e = configuredSetupASR(data, "node", lecture.ASRConfig{Engine: "whisper"}); e != nil || found {
		t.Fatal("explicit whisper should not touch optional setup")
	}
	if _, _, e = configuredSetupASR(data, "node", lecture.ASRConfig{Engine: "auto", Runner: "explicit"}); e == nil {
		t.Fatal("explicit paths combined with profile")
	}
}
