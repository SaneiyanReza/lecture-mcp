package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/SaneiyanReza/lecture-mcp/internal/lecture"
)

const tinyASRRelease = "v0.2.0-beta.1"
const tinyASRModelRevision = "7a22af6ecb5b28aab96afb92be6b528b079a4d7d"
const tinyASRRuntimeRevision = "39021c5372df3d311c9968583c60331e03ab097b"

type setupAsset struct {
	Name, Remote, SHA256             string
	Size                             int64
	CompressedName, CompressedSHA256 string
	CompressedSize                   int64
}

func tinyASRAssets() []setupAsset {
	runnerBase := "https://raw.githubusercontent.com/SaneiyanReza/lecture-mcp/" + tinyASRRelease + "/integrations/tinyasr/"
	hf := "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + tinyASRModelRevision + "/models/"
	return []setupAsset{
		{Name: "runner.cjs", Remote: runnerBase + "runner.cjs", SHA256: "42a6b4f5c16592c242a399682e5a53b7dda84926d9673fe10dfeaed733bd7e27", Size: 6509},
		{Name: "LICENSE", Remote: runnerBase + "LICENSE", SHA256: "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986", Size: 35149},
		{Name: "tinyasr.wasm", Remote: "https://raw.githubusercontent.com/dkaraush/tinyasr/" + tinyASRRuntimeRevision + "/web/tinyasr-relaxed.wasm", SHA256: "02f5b68c069a71596817992adfdfeb1657e979b39fdb9463c48ecbef7acf1e1d", Size: 881201},
		{Name: "fa.tzf", Remote: hf + "fa.tzf.gz", SHA256: "a80a02ad9ebf8d07b44ab748f7117a76406dab060b4db24d919095e4aab18d8e", Size: 40114515, CompressedName: "fa.tzf.gz", CompressedSHA256: "88dce8f9af55e337f325834222808017fe5764a35e5a8ac52375b4779808e71f", CompressedSize: 35815690},
		{Name: "silero_vad.onnx", Remote: hf + "silero_vad.onnx.gz", SHA256: "f6f4407b41e05e277e7f5cfd9b9ae957b1dfe763c6076a934734c0b448e09b31", Size: 2204103, CompressedName: "silero_vad.onnx.gz", CompressedSHA256: "4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13", CompressedSize: 1936861},
	}
}

func trustedSetupURL(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "raw.githubusercontent.com" || host == "huggingface.co" || strings.HasSuffix(host, ".huggingface.co") || strings.HasSuffix(host, ".hf.co")
}
func setupHTTPClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 8 || !trustedSetupURL(req.URL) {
			return errors.New("untrusted setup asset redirect")
		}
		return nil
	}}
}
func verifySetupFile(p string, size int64, want string) error {
	info, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return fmt.Errorf("invalid file type or size: %s", filepath.Base(p))
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, io.LimitReader(f, size+1)); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		return fmt.Errorf("checksum mismatch: %s", filepath.Base(p))
	}
	return nil
}
func copySetupAsset(r io.Reader, dest string, size int64, want string) error {
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, size+1))
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if n != size || hex.EncodeToString(h.Sum(nil)) != want {
		return fmt.Errorf("asset size or SHA-256 mismatch: %s", filepath.Base(dest))
	}
	return nil
}
func downloadSetupAsset(ctx context.Context, client *http.Client, from, dest string, size int64, want string) error {
	u, err := url.Parse(from)
	if err != nil || !trustedSetupURL(u) {
		return errors.New("untrusted setup asset URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", filepath.Base(dest), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", filepath.Base(dest), resp.StatusCode)
	}
	return copySetupAsset(resp.Body, dest, size, want)
}
func readSetupSource(src, dest string, size int64, want string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("setup source must be a regular file")
	}
	return copySetupAsset(f, dest, size, want)
}

type setupOptions struct {
	InstallDir, AssetsDir, RunnerDir string
	Offline                          bool
}

func prepareSetupAsset(ctx context.Context, client *http.Client, stage string, a setupAsset, opt setupOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dest := filepath.Join(stage, a.Name)
	local := opt.AssetsDir
	if a.Name == "runner.cjs" || a.Name == "LICENSE" || a.Name == "catalog.json" {
		local = opt.RunnerDir
	}
	if local != "" {
		if p := filepath.Join(local, a.Name); fileExists(p) {
			return readSetupSource(p, dest, a.Size, a.SHA256)
		}
	}
	if a.CompressedName != "" {
		compressed := filepath.Join(stage, a.CompressedName)
		if local != "" && fileExists(filepath.Join(local, a.CompressedName)) {
			if err := readSetupSource(filepath.Join(local, a.CompressedName), compressed, a.CompressedSize, a.CompressedSHA256); err != nil {
				return err
			}
		} else {
			if opt.Offline || local != "" {
				return fmt.Errorf("missing verified local asset %s", a.CompressedName)
			}
			if err := downloadSetupAsset(ctx, client, a.Remote, compressed, a.CompressedSize, a.CompressedSHA256); err != nil {
				return err
			}
		}
		f, err := os.Open(compressed)
		if err != nil {
			return err
		}
		g, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return err
		}
		err = copySetupAsset(g, dest, a.Size, a.SHA256)
		_ = g.Close()
		_ = f.Close()
		if err != nil {
			return err
		}
		return os.Remove(compressed)
	}
	if opt.Offline || local != "" {
		return fmt.Errorf("missing verified local asset %s", a.Name)
	}
	return downloadSetupAsset(ctx, client, a.Remote, dest, a.Size, a.SHA256)
}
func fileExists(p string) bool { _, e := os.Stat(p); return e == nil }

// Setup publishes a completely verified directory only after all assets and local runtime
// checks pass. Never replace an existing installation or remove user files.
func installTinyASR(ctx context.Context, opt setupOptions, assets []setupAsset, client *http.Client, check func(string) error) error {
	dir := opt.InstallDir
	if info, err := os.Lstat(dir); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("setup destination is not a regular directory")
		}
		for _, a := range assets {
			if e := verifySetupFile(filepath.Join(dir, a.Name), a.Size, a.SHA256); e != nil {
				return fmt.Errorf("existing installation not verified; choose a different --install-dir: %w", e)
			}
		}
		return check(dir)
	} else if !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	lock := dir + ".setup-lock"
	if err := os.Mkdir(lock, 0700); err != nil {
		return errors.New("setup already running or interrupted; inspect the setup lock before retrying")
	}
	defer os.Remove(lock)
	stage, err := os.MkdirTemp(parent, ".tinyasr-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, a := range assets {
		fmt.Fprintln(os.Stderr, "Verifying", a.Name)
		if err = prepareSetupAsset(ctx, client, stage, a, opt); err != nil {
			return err
		}
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = check(stage); err != nil {
		return err
	}
	if _, err = os.Lstat(dir); !os.IsNotExist(err) {
		return errors.New("setup destination appeared during installation; refusing overwrite")
	}
	return os.Rename(stage, dir)
}
func setupSelfTest(ctx context.Context, node, dir string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	// Construct a tiny canonical silent WAV (no user recording or network).
	temp, e := os.MkdirTemp(filepath.Dir(dir), ".tinyasr-selftest-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	wav := filepath.Join(temp, "silence.wav")
	// 16 kHz, mono, PCM16, 1 second.
	header := []byte{82, 73, 70, 70, 36, 125, 0, 0, 87, 65, 86, 69, 102, 109, 116, 32, 16, 0, 0, 0, 1, 0, 1, 0, 128, 62, 0, 0, 0, 125, 0, 0, 2, 0, 16, 0, 100, 97, 116, 97, 0, 125, 0, 0}
	if e = os.WriteFile(wav, append(header, make([]byte, 32000)...), 0600); e != nil {
		return e
	}
	output := filepath.Join(temp, "transcript.json")
	cmd := exec.CommandContext(ctx, node, filepath.Join(dir, "runner.cjs"), "--input", wav, "--output", output, "--partial-path", filepath.Join(temp, "partial.json"), "--progress-path", filepath.Join(temp, "progress.json"), "--language", "fa", "--model", dir)
	cmd.Env = []string{"DO_NOT_TRACK=1"}
	for _, v := range os.Environ() {
		n, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(n) {
		case "PATH", "SYSTEMROOT", "WINDIR", "TEMP", "TMP", "TMPDIR":
			cmd.Env = append(cmd.Env, v)
		}
	}
	if b, e := cmd.CombinedOutput(); e != nil {
		return fmt.Errorf("TinyASR local self-test failed: %w (%s)", e, strings.TrimSpace(string(b)))
	}
	b, e := os.ReadFile(output)
	if e != nil {
		return e
	}
	var segments []json.RawMessage
	if e = json.Unmarshal(b, &segments); e != nil || segments == nil || len(segments) != 0 {
		return errors.New("TinyASR silence self-test did not return an empty array")
	}
	return nil
}
func setupTinyASR(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("setup tinyasr", flag.ContinueOnError)
	lang := f.String("language", "fa", "supported spoken language (fa)")
	clientName := f.String("client", "codex", "codex, cursor, or claude")
	root := f.String("data-dir", lecture.DefaultRoot(), "private lecture data directory")
	install := f.String("install-dir", "", "optional absolute engine directory (default <data-dir>/engines/tinyasr-fa-v10)")
	node := f.String("node", "node", "existing Node executable; no installation")
	assets := f.String("assets-dir", "", "optional local verified models/WASM directory")
	runner := f.String("runner-dir", "", "optional local integration source directory")
	ff := f.String("ffmpeg", "ffmpeg", "FFmpeg executable or path")
	uv := f.String("uv", "uv", "uv executable for optional Whisper fallback")
	whisper := f.String("whisper-python", "", "existing absolute Python with Whisper installed")
	model := f.String("model", "small", "optional Whisper fallback model")
	yes := f.Bool("yes", false, "consent to verified local writes and public asset downloads")
	offline := f.Bool("offline", false, "use only local verified files, no downloads")
	whisperOnline := f.Bool("allow-whisper-downloads", false, "explicitly permit Whisper first-use dependency/model downloads in generated configuration")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 {
		return errors.New("unexpected setup positional arguments")
	}
	if strings.ToLower(*lang) != "fa" && strings.ToLower(*lang) != "fa-ir" {
		return errors.New("initial setup supports Persian (fa) only; Whisper remains available")
	}
	exe, e := currentExecutable()
	if e != nil {
		return e
	}
	rootAbs, e := filepath.Abs(*root)
	if e != nil {
		return e
	}
	dir := *install
	if dir == "" {
		dir = filepath.Join(rootAbs, "engines", "tinyasr-fa-v10")
	}
	if !filepath.IsAbs(dir) {
		return errors.New("--install-dir must be absolute")
	}
	if *assets != "" {
		*assets, e = filepath.Abs(*assets)
		if e != nil {
			return e
		}
	}
	if *runner != "" {
		*runner, e = filepath.Abs(*runner)
		if e != nil {
			return e
		}
	}
	if *runner == "" && fileExists(filepath.Join("integrations", "tinyasr", "runner.cjs")) {
		*runner, e = filepath.Abs(filepath.Join("integrations", "tinyasr"))
		if e != nil {
			return e
		}
	}
	// Validate the client and configuration before any download or write.
	if _, e = configText(*clientName, exe, rootAbs, *ff, *uv, *model, "auto", filepath.Join(dir, "node-placeholder"), dir, *whisper, filepath.Join(dir, "runner.cjs"), !*whisperOnline); e != nil {
		return e
	}
	if !*yes {
		return printJSON(map[string]any{"action": "plan_only", "install_dir": dir, "language": "fa", "client": *clientName, "offline": *offline, "model_revision": tinyASRModelRevision, "runtime_revision": tinyASRRuntimeRevision, "license": "GPL-3.0-or-later independent runner and TinyASR; see https://github.com/dkaraush/tinyasr and https://huggingface.co/TelegramMessenger/TinyASR", "next": "Review these paths and license, then repeat with --yes. Requires existing Node.js; no client or system settings are modified."})
	}
	nodeExe, e := exec.LookPath(*node)
	if e != nil {
		return errors.New("Node.js is required for TinyASR; install it independently from its official source or specify --node")
	}
	nodeExe, e = filepath.Abs(nodeExe)
	if e != nil {
		return e
	}
	if e = installTinyASR(ctx, setupOptions{InstallDir: dir, AssetsDir: *assets, RunnerDir: *runner, Offline: *offline}, tinyASRAssets(), setupHTTPClient(), func(d string) error { return setupSelfTest(ctx, nodeExe, d) }); e != nil {
		return e
	}
	output, e := configText(*clientName, exe, rootAbs, *ff, *uv, *model, "auto", nodeExe, dir, *whisper, filepath.Join(dir, "runner.cjs"), !*whisperOnline)
	if e != nil {
		return e
	}
	fmt.Fprintln(os.Stderr, "TinyASR Persian setup and local silence self-test verified. Copy/merge the printed MCP entry; no client settings changed.")
	fmt.Print(output)
	return nil
}
