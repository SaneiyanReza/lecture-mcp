package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigCopyPaste(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "folder with spaces", "lecture-mcp.exe")
	data := filepath.Join(dir, "my lecture files")
	for _, client := range []string{"cursor", "claude"} {
		s, e := configText(client, exe, data, "ffmpeg", "uv", "small", "auto", "", "", "", "", false)
		if e != nil {
			t.Fatal(e)
		}
		var doc struct {
			MCP map[string]struct {
				Command string
				Args    []string
			} `json:"mcpServers"`
		}
		if e = json.Unmarshal([]byte(s), &doc); e != nil {
			t.Fatal(e)
		}
		entry := doc.MCP["lecture-mcp"]
		if entry.Command != exe || len(entry.Args) < 3 || entry.Args[2] != data {
			t.Fatalf("bad config %+v", entry)
		}
	}
	s, e := configText("codex", exe, data, "ffmpeg", "uv", "small", "auto", "", "", "", "", false)
	if e != nil || !strings.Contains(s, "[mcp_servers.lecture-mcp]") || !strings.Contains(s, `"serve", "--data-dir"`) {
		t.Fatalf("bad TOML %q %v", s, e)
	}
	if _, e = configText("codex", "relative", data, "ffmpeg", "uv", "small", "auto", "", "", "", "", false); e == nil {
		t.Fatal("relative command accepted")
	}
	if _, e = configText("codex", exe, data, "ffmpeg", "uv", "small", "external", "", "", "", "", false); e == nil {
		t.Fatal("external without runner accepted")
	}
}
