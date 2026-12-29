package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/SaneiyanReza/lecture-mcp/internal/lecture"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Public factual setup catalog, not executable runner code.
//
//go:embed tinyasr_multilingual_catalog.json
var multilingualCatalogBytes []byte

const multilingualRelease = "v0.3.0-beta.1"
const multilingualProfile = "tinyasr-multilingual-v10"
const multilingualSource = "integrations/tinyasr-multilingual"

type multilingualArtifact struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type multilingualPack struct {
	multilingualArtifact
	File      string   `json:"file"`
	Languages []string `json:"languages"`
}
type multilingualCatalog struct {
	RuntimeRevision string                          `json:"runtime_revision"`
	ModelRevision   string                          `json:"model_revision"`
	Common          map[string]multilingualArtifact `json:"common"`
	Packs           []multilingualPack              `json:"packs"`
}

func loadMultilingualCatalog() (multilingualCatalog, error) {
	var c multilingualCatalog
	err := json.Unmarshal(multilingualCatalogBytes, &c)
	return c, err
}
func (p multilingualPack) stem() string { return strings.TrimSuffix(p.File, ".tzf.gz") }
func resolveMultilingualPack(c multilingualCatalog, input string) (multilingualPack, string, error) {
	lang := strings.ToLower(strings.TrimSpace(input))
	aliases := map[string]string{"fa-ir": "fa", "nb": "no-bokmål", "no": "no-bokmål", "nn": "no-nynorsk", "zh": "zh-hans", "uz": "uz-latn", "kmr": "ku-kurmanji", "ckb": "ku-sorani", "sr-latn": "sr_latn"}
	if a := aliases[lang]; a != "" {
		lang = a
	}
	find := func(code string) (multilingualPack, string, bool) {
		for _, p := range c.Packs {
			if code == "bn" && p.File != "bn.tzf.gz" {
				continue
			}
			for _, l := range p.Languages {
				if strings.EqualFold(l, code) {
					return p, l, true
				}
			}
		}
		return multilingualPack{}, "", false
	}
	if p, l, ok := find(lang); ok {
		return p, l, nil
	}
	if a, b, ok := strings.Cut(lang, "-"); ok && len(a) >= 2 && len(a) <= 3 && len(b) == 2 {
		if p, l, ok := find(a); ok {
			return p, l, nil
		}
	}
	return multilingualPack{}, "", fmt.Errorf("unsupported TinyASR spoken language %q; choose an explicit supported language or Whisper", input)
}
func multilingualRuntimeAssets(c multilingualCatalog) []setupAsset {
	base := "https://raw.githubusercontent.com/SaneiyanReza/lecture-mcp/" + multilingualRelease + "/" + multilingualSource + "/"
	hf := "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + c.ModelRevision + "/models/"
	out := []setupAsset{{Name: "runner.cjs", Remote: base + "runner.cjs", SHA256: "1b476e4d9718aa1e7b089f0064e689530ecaf0c232f3d3649ebdf9c635690831", Size: 12351}, {Name: "LICENSE", Remote: base + "LICENSE", SHA256: "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986", Size: 35149}, {Name: "catalog.json", Remote: base + "catalog.json", SHA256: "5059b9a46dcfc4a7e37342d274599b6c3dd8ed42b17e8c33d7e081b4b4223ac3", Size: 8674}}
	out = append(out, setupAsset{Name: "UPSTREAM-LICENSE", Remote: "https://raw.githubusercontent.com/dkaraush/tinyasr/" + c.RuntimeRevision + "/LICENSE", SHA256: "cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30", Size: 11358})
	for _, name := range []string{"tinyasr.wasm", "silero_vad.onnx.gz", "tinylid.bin.gz"} {
		a := c.Common[name]
		remote := hf + name
		if name == "tinyasr.wasm" {
			remote = "https://raw.githubusercontent.com/dkaraush/tinyasr/" + c.RuntimeRevision + "/web/tinyasr-relaxed.wasm"
		}
		out = append(out, setupAsset{Name: name, Remote: remote, SHA256: a.SHA256, Size: a.Size})
	}
	return out
}
func multilingualPackAsset(c multilingualCatalog, p multilingualPack) setupAsset {
	return setupAsset{Name: p.File, Remote: "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + c.ModelRevision + "/models/" + p.File, SHA256: p.SHA256, Size: p.Size}
}
func multilingualSelfTest(ctx context.Context, node, profile, language string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	temp, e := os.MkdirTemp(profile, ".selftest-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	wav := filepath.Join(temp, "silence.wav")
	header := []byte{82, 73, 70, 70, 36, 125, 0, 0, 87, 65, 86, 69, 102, 109, 116, 32, 16, 0, 0, 0, 1, 0, 1, 0, 128, 62, 0, 0, 0, 125, 0, 0, 2, 0, 16, 0, 100, 97, 116, 97, 0, 125, 0, 0}
	if e = os.WriteFile(wav, append(header, make([]byte, 32000)...), 0600); e != nil {
		return e
	}
	out := filepath.Join(temp, "transcript.json")
	cmd := exec.CommandContext(ctx, node, filepath.Join(profile, "runtime", "runner.cjs"), "--input", wav, "--output", out, "--partial-path", filepath.Join(temp, "partial.json"), "--progress-path", filepath.Join(temp, "progress.json"), "--language", language, "--model", profile)
	cmd.Env = []string{"DO_NOT_TRACK=1"}
	for _, v := range os.Environ() {
		n, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(n) {
		case "PATH", "SYSTEMROOT", "WINDIR", "TEMP", "TMP", "TMPDIR":
			cmd.Env = append(cmd.Env, v)
		}
	}
	if b, e := cmd.CombinedOutput(); e != nil {
		if language == "auto" {
			p, readErr := os.ReadFile(filepath.Join(temp, "progress.json"))
			var result struct {
				ErrorCode string `json:"error_code"`
			}
			if readErr == nil && json.Unmarshal(p, &result) == nil && result.ErrorCode == "language_uncertain" {
				return nil
			}
		}
		return fmt.Errorf("TinyASR multilingual %s self-test failed: %w (%s)", language, e, strings.TrimSpace(string(b)))
	}
	if language == "auto" {
		return errors.New("TinyLID silence self-test unexpectedly guessed a language")
	}
	b, e := os.ReadFile(out)
	if e != nil {
		return e
	}
	var seg []json.RawMessage
	if e = json.Unmarshal(b, &seg); e != nil || seg == nil || len(seg) != 0 {
		return errors.New("silence self-test returned invalid speech")
	}
	return nil
}
func setupMultilingualTinyASR(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("setup tinyasr --multilingual", flag.ContinueOnError)
	languages := f.String("language", "fa", "explicit spoken language packs, comma separated (e.g. fa,en)")
	clientName := f.String("client", "codex", "codex, cursor, or claude")
	root := f.String("data-dir", lecture.DefaultRoot(), "private data directory")
	install := f.String("install-dir", "", "optional absolute multilingual profile directory")
	node := f.String("node", "node", "existing Node executable")
	assets := f.String("assets-dir", "", "optional verified local assets directory (compressed files)")
	runner := f.String("runner-dir", "", "optional local integration source directory")
	ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable or path")
	uv := f.String("uv", "uv", "optional Whisper uv")
	whisper := f.String("whisper-python", "", "optional existing Whisper Python")
	model := f.String("model", "small", "optional Whisper model")
	yes := f.Bool("yes", false, "consent to verified local writes and public asset downloads")
	offline := f.Bool("offline", false, "only local verified files")
	whisperOnline := f.Bool("allow-whisper-downloads", false, "permit optional Whisper model/dependency downloads")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 {
		return errors.New("unexpected setup positional argument")
	}
	c, e := loadMultilingualCatalog()
	if e != nil {
		return e
	}
	var packs []multilingualPack
	var testLanguages []string
	seen := map[string]bool{}
	for _, lang := range strings.Split(*languages, ",") {
		p, l, e := resolveMultilingualPack(c, lang)
		if e != nil {
			return e
		}
		if !seen[p.File] {
			packs = append(packs, p)
			testLanguages = append(testLanguages, l)
			seen[p.File] = true
		}
	}
	rootAbs, e := filepath.Abs(*root)
	if e != nil {
		return e
	}
	profile := *install
	if profile == "" {
		profile = filepath.Join(rootAbs, "engines", multilingualProfile)
	}
	if !filepath.IsAbs(profile) {
		return errors.New("--install-dir must be absolute")
	}
	exe, e := currentExecutable()
	if e != nil {
		return e
	}
	runtime := filepath.Join(profile, "runtime")
	if _, e = configText(*clientName, exe, rootAbs, *ff, *uv, *model, "auto", filepath.Join(profile, "node-placeholder"), profile, *whisper, filepath.Join(runtime, "runner.cjs"), !*whisperOnline, true); e != nil {
		return e
	}
	// Inspect only the named profile and its direct packs directory. Refuse an existing symlink or non-directory.
	for _, p := range []string{profile, filepath.Join(profile, "packs")} {
		if info, e := os.Lstat(p); e == nil {
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("invalid multilingual setup directory")
			}
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	if !*yes {
		return printJSON(map[string]any{"action": "plan_only", "install_dir": profile, "client": *clientName, "packs": packs, "language_detection": "auto with installed packs; missing pack requires explicit setup", "model_revision": c.ModelRevision, "runtime_revision": c.RuntimeRevision, "next": "Review the selected public assets and licenses, then repeat with --yes; no client or system settings are modified"})
	}
	nodeExe, e := exec.LookPath(*node)
	if e != nil {
		return errors.New("Node.js is required; supply existing --node")
	}
	nodeExe, e = filepath.Abs(nodeExe)
	if e != nil {
		return e
	}
	if *assets != "" {
		*assets, e = filepath.Abs(*assets)
		if e != nil {
			return e
		}
	}
	if *runner == "" && fileExists(filepath.Join(multilingualSource, "runner.cjs")) {
		*runner = multilingualSource
	}
	if *runner != "" {
		*runner, e = filepath.Abs(*runner)
		if e != nil {
			return e
		}
	}
	if e = installTinyASR(ctx, setupOptions{InstallDir: runtime, AssetsDir: *assets, RunnerDir: *runner, Offline: *offline}, multilingualRuntimeAssets(c), setupHTTPClient(), func(d string) error {
		cmd := exec.CommandContext(ctx, nodeExe, "--check", filepath.Join(d, "runner.cjs"))
		return cmd.Run()
	}); e != nil {
		return e
	}
	for i, p := range packs {
		dir := filepath.Join(profile, "packs", p.stem())
		if e = installTinyASR(ctx, setupOptions{InstallDir: dir, AssetsDir: *assets, Offline: *offline}, []setupAsset{multilingualPackAsset(c, p)}, setupHTTPClient(), func(string) error { return nil }); e != nil {
			return e
		}
		if e = multilingualSelfTest(ctx, nodeExe, profile, testLanguages[i]); e != nil {
			return e
		}
	}
	if e = multilingualSelfTest(ctx, nodeExe, profile, "auto"); e != nil {
		return e
	}
	cfg, e := configText(*clientName, exe, rootAbs, *ff, *uv, *model, "auto", nodeExe, profile, *whisper, filepath.Join(runtime, "runner.cjs"), !*whisperOnline, true)
	if e != nil {
		return e
	}
	fmt.Fprintln(os.Stderr, "Multilingual TinyASR runtime and requested packs verified; merge printed MCP configuration manually.")
	fmt.Print(cfg)
	return nil
}
