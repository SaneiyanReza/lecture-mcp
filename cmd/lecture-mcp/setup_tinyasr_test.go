package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func testAsset(name string, data []byte) setupAsset {
	return setupAsset{Name: name, Size: int64(len(data)), SHA256: digest(data)}
}
func TestSetupPinnedSourceMatchesTrackedFiles(t *testing.T) {
	for _, a := range tinyASRAssets()[:2] {
		if e := verifySetupFile(filepath.Join("..", "..", "integrations", "tinyasr", a.Name), a.Size, a.SHA256); e != nil {
			t.Fatal(e)
		}
	}
}
func TestSetupOfflineInstallReuseAndNoOverwrite(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "assets")
	os.Mkdir(source, 0700)
	for n, data := range map[string][]byte{"model": []byte("model"), "runner.cjs": []byte("runner")} {
		if e := os.WriteFile(filepath.Join(source, n), data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	dir := filepath.Join(root, "path with spaces", "engine")
	a := []setupAsset{testAsset("model", []byte("model")), testAsset("runner.cjs", []byte("runner"))}
	opt := setupOptions{InstallDir: dir, AssetsDir: source, RunnerDir: source, Offline: true}
	calls := 0
	check := func(p string) error {
		calls++
		return verifySetupFile(filepath.Join(p, "model"), a[0].Size, a[0].SHA256)
	}
	if e := installTinyASR(context.Background(), opt, a, nil, check); e != nil {
		t.Fatal(e)
	}
	if e := installTinyASR(context.Background(), opt, a, nil, check); e != nil || calls != 2 {
		t.Fatalf("reuse %v calls=%d", e, calls)
	}
	path := filepath.Join(dir, "model")
	if e := os.WriteFile(path, []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := installTinyASR(context.Background(), opt, a, nil, check); e == nil {
		t.Fatal("corrupt existing installation accepted")
	}
	if b, e := os.ReadFile(path); e != nil || string(b) != "changed" {
		t.Fatal("existing asset overwritten")
	}
}
func TestSetupOfflineGzipAndFailures(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "assets")
	os.Mkdir(source, 0700)
	data := []byte("verified model")
	var buf bytes.Buffer
	g := gzip.NewWriter(&buf)
	g.Write(data)
	g.Close()
	os.WriteFile(filepath.Join(source, "model.gz"), buf.Bytes(), 0600)
	a := testAsset("model", data)
	a.CompressedName = "model.gz"
	a.CompressedSHA256 = digest(buf.Bytes())
	a.CompressedSize = int64(buf.Len())
	opt := setupOptions{InstallDir: filepath.Join(root, "good"), AssetsDir: source, Offline: true}
	check := func(p string) error { return verifySetupFile(filepath.Join(p, "model"), a.Size, a.SHA256) }
	if e := installTinyASR(context.Background(), opt, []setupAsset{a}, nil, check); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"bad", "missing", "cancel", "selftest"} {
		opt.InstallDir = filepath.Join(root, name)
		switch name {
		case "bad":
			wrong := a
			wrong.CompressedSHA256 = strings.Repeat("0", 64)
			if e := installTinyASR(context.Background(), opt, []setupAsset{wrong}, nil, check); e == nil {
				t.Fatal("bad checksum accepted")
			}
		case "missing":
			missing := testAsset("missing", []byte("bad"))
			if e := installTinyASR(context.Background(), opt, []setupAsset{missing}, nil, check); e == nil {
				t.Fatal("missing offline asset accepted")
			}
		case "cancel":
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if e := installTinyASR(ctx, opt, []setupAsset{a}, nil, check); e == nil {
				t.Fatal("cancel accepted")
			}
		case "selftest":
			if e := installTinyASR(context.Background(), opt, []setupAsset{a}, nil, func(string) error { return errors.New("bad runtime") }); e == nil {
				t.Fatal("failed self-test accepted")
			}
		}
		if _, e := os.Lstat(opt.InstallDir); !os.IsNotExist(e) {
			t.Fatalf("partial setup installed: %s", name)
		}
		if _, e := os.Stat(opt.InstallDir + ".setup-lock"); !os.IsNotExist(e) {
			t.Fatal("lock left after handled failure")
		}
	}
}
func TestSetupLockAndURLRestrictions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "engine")
	os.Mkdir(dir+".setup-lock", 0700)
	if e := installTinyASR(context.Background(), setupOptions{InstallDir: dir, Offline: true}, nil, nil, func(string) error { return nil }); e == nil {
		t.Fatal("lock ignored")
	}
	for _, s := range []string{"https://huggingface.co/path", "https://cas-bridge.xethub.hf.co/path", "https://raw.githubusercontent.com/a/b"} {
		u, _ := url.Parse(s)
		if !trustedSetupURL(u) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"http://huggingface.co/path", "https://huggingface.co.evil.example/a", "https://user@huggingface.co/a", "https://127.0.0.1/a", "https://raw.githubusercontent.com:8443/a"} {
		u, _ := url.Parse(s)
		if trustedSetupURL(u) {
			t.Fatal(s)
		}
	}
}
