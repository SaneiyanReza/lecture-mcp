package lecture

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Use the test binary as a tiny cross-platform fake executable. The production server
// never runs this entry point; it exercises argument parsing without shell/powershell dependencies.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "--hold-lock" {
		unlock, err := acquireTranscriptionLock(os.Args[2])
		if err != nil {
			os.Exit(11)
		}
		defer unlock()
		if err = os.WriteFile(filepath.Join(os.Args[2], "lock-ready"), []byte("ready"), 0600); err != nil {
			os.Exit(12)
		}
		time.Sleep(time.Hour)
		os.Exit(0)
	}

	if len(os.Args) < 2 || os.Args[1] != "--input" {
		os.Exit(m.Run())
	}
	fs := flag.NewFlagSet("fake-external", flag.ContinueOnError)
	input := fs.String("input", "", "")
	output := fs.String("output", "", "")
	lang := fs.String("language", "", "")
	partial := fs.String("partial-path", "", "")
	progress := fs.String("progress-path", "", "")
	model := fs.String("model", "", "")
	if e := fs.Parse(os.Args[1:]); e != nil || !filepath.IsAbs(*input) || !filepath.IsAbs(*output) || !filepath.IsAbs(*partial) || !filepath.IsAbs(*progress) || *lang != "fa" || !filepath.IsAbs(*model) {
		os.Exit(3)
	}
	if _, e := os.Stat(*input); e != nil {
		os.Exit(4)
	}
	modeBytes, _ := os.ReadFile(filepath.Join(*model, "fixture-mode"))
	mode := string(modeBytes)
	if os.Getenv("LECTURE_MCP_TEST_SECRET") != "" {
		os.Exit(9)
	}
	if mode == "slow" {
		time.Sleep(time.Hour)
	}
	if mode == "fail" {
		os.Exit(5)
	}
	end := int64(900)
	if mode == "bad-timestamp" {
		end = 999999
	}
	b, _ := json.Marshal([]Segment{{StartMS: 10, EndMS: end, Text: "synthetic external transcript"}})
	if mode == "scripted-lecture" {
		var e error
		b, e = os.ReadFile(filepath.Join(*model, "fixture-transcript.json"))
		if e != nil {
			os.Exit(10)
		}
	}
	if e := os.WriteFile(*output, b, 0600); e != nil {
		os.Exit(6)
	}
	if e := os.WriteFile(*partial, b, 0600); e != nil {
		os.Exit(7)
	}
	if e := os.WriteFile(*progress, []byte(`{"segments":1,"last_end_ms":900}`), 0600); e != nil {
		os.Exit(8)
	}
	os.Exit(0)
}

func TestASREngineSelection(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		config     ASRConfig
		lang, want string
	}{
		{ASRConfig{}, "fa", "whisper"},
		{ASRConfig{Runner: exe}, "fa", "external"},
		{ASRConfig{Runner: exe}, "fa-IR", "external"},
		{ASRConfig{Runner: exe}, "en", "whisper"},
		{ASRConfig{Runner: exe}, "auto", "whisper"},
		{ASRConfig{Engine: "whisper", Runner: exe}, "fa", "whisper"},
		{ASRConfig{Engine: "external", Runner: exe}, "en", "external"},
	} {
		got, e := tc.config.Select(tc.lang)
		if e != nil || got != tc.want {
			t.Fatalf("select(%+v,%s): %s %v", tc.config, tc.lang, got, e)
		}
	}
	for _, cfg := range []ASRConfig{{Engine: "external"}, {Engine: "external", Runner: "relative"}, {Engine: "bogus"}, {Engine: "external", Runner: exe, Model: "relative"}} {
		if _, e := cfg.Select("fa"); e == nil {
			t.Fatalf("accepted config %+v", cfg)
		}
	}
}

func setupExternal(t *testing.T) (string, string, string, ASRConfig) {
	t.Helper()
	root := t.TempDir()
	id := strings.Repeat("e", 24)
	dir, _ := Dir(root, id)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	pcm := make([]byte, 32000)
	if e := os.WriteFile(filepath.Join(dir, "lecture.wav"), append(wavHeader(uint32(len(pcm))), pcm...), 0600); e != nil {
		t.Fatal(e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	model := t.TempDir()
	return root, id, dir, ASRConfig{Engine: "auto", Runner: exe, Model: model}
}
func TestExternalASRCompleteWithoutUV(t *testing.T) {
	root, id, dir, cfg := setupExternal(t)
	if e := SaveManifest(dir, Manifest{ID: id, Audio: "lecture.wav", DurationMS: 1000}); e != nil {
		t.Fatal(e)
	}
	t.Setenv("LECTURE_MCP_TEST_SECRET", "synthetic-secret")
	m, e := TranscribeExisting(context.Background(), root, id, Options{ASR: cfg, Language: "fa", Transcriber: "nonexistent-uv"})
	if e != nil || m.TranscriptEngine != "external" || len(m.Transcript) != 1 {
		t.Fatalf("external result %+v %v", m, e)
	}
	chunk, e := Content(m, 0, 1000)
	if e != nil || chunk.TranscriptEngine != "external" || len(chunk.Transcript) != 1 {
		t.Fatalf("chunk %+v %v", chunk, e)
	}
	if Describe(root, m).TranscriptEngine != "external" {
		t.Fatal("summary engine missing")
	}
}
func TestExternalASRInvalidResultRetainsWhisper(t *testing.T) {
	root, id, dir, cfg := setupExternal(t)
	old := Manifest{ID: id, Audio: "lecture.wav", DurationMS: 1000, TranscriptEngine: "whisper", Transcript: []Segment{{0, 700, "old"}}}
	if e := SaveManifest(dir, old); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(cfg.Model, "fixture-mode"), []byte("bad-timestamp"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := TranscribeExisting(context.Background(), root, id, Options{ASR: cfg, Language: "fa"}); e == nil || !strings.Contains(e.Error(), "invalid") {
		t.Fatalf("unexpected result %v", e)
	}
	read, e := LoadManifest(dir)
	if e != nil || read.TranscriptEngine != "whisper" || len(read.Transcript) != 1 || read.Transcript[0].Text != "old" {
		t.Fatalf("previous transcript lost %+v %v", read, e)
	}
}
func TestCacheDoesNotSilentlyReuseDifferentASREngine(t *testing.T) {
	root := t.TempDir()
	p := zipFixture(t, map[string]string{"ftcontent1.xml": "<root/>"})
	m, e := Prepare(context.Background(), root, Options{Input: p, SkipTranscript: true})
	if e != nil {
		t.Fatal(e)
	}
	m.Transcript = []Segment{{0, 1, "prior"}}
	m.TranscriptEngine = "whisper"
	dir, _ := Dir(root, m.ID)
	if e = SaveManifest(dir, m); e != nil {
		t.Fatal(e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Prepare(context.Background(), root, Options{Input: p, Language: "fa", ASR: ASRConfig{Runner: exe}}); e == nil || !strings.Contains(e.Error(), "cached transcript uses whisper") {
		t.Fatalf("unexpected cache result: %v", e)
	}
}
func TestWaveDurationAndSegments(t *testing.T) {
	p := filepath.Join(t.TempDir(), "one.wav")
	pcm := make([]byte, 32000)
	if e := os.WriteFile(p, append(wavHeader(uint32(len(pcm))), pcm...), 0600); e != nil {
		t.Fatal(e)
	}
	if dur, e := waveDurationMS(p); e != nil || dur != 1000 {
		t.Fatalf("duration %d %v", dur, e)
	}
	for i, segs := range [][]Segment{{{0, 1001, "x"}}, {{12, 12, "x"}}, {{0, 10, " "}}, {{20, 30, "a"}, {10, 40, "b"}}} {
		if e := validateSegments(segs, 1000); e == nil {
			t.Fatal(fmt.Sprintf("accepted invalid case %d", i))
		}
	}
}

func TestExternalTrustedScriptArgument(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "trusted script.cjs")
	if e = os.WriteFile(script, []byte("fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	c := ASRConfig{Runner: exe, RunnerScript: script}
	if x, e := c.Select("fa"); e != nil || x != "external" {
		t.Fatal(x, e)
	}
	if _, e := c.executable(); e != nil {
		t.Fatal(e)
	}
	a := c.args("input", "out", "partial", "progress", "fa")
	if a[0] != script || a[1] != "--input" || a[2] != "input" {
		t.Fatal(a)
	}
	c.RunnerScript = "relative.cjs"
	if _, e := c.Select("fa"); e == nil {
		t.Fatal("relative script accepted")
	}
	c.Runner = ""
	if _, e := c.Select("fa"); e == nil {
		t.Fatal("script without runner accepted")
	}
}

func TestMultilingualSelectionAndProvenance(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cfg := ASRConfig{Runner: exe, RunnerScript: exe, PreferExternal: true}
	for _, lang := range []string{"fa", "en", "auto", ""} {
		got, e := cfg.Select(lang)
		if e != nil || got != "external" {
			t.Fatalf("select %q: %s %v", lang, got, e)
		}
	}
	explicit := cfg
	explicit.Engine = "tinyasr"
	if got, e := explicit.Select("auto"); e != nil || got != "external" {
		t.Fatalf("explicit TinyASR %s %v", got, e)
	}
	if _, e = (ASRConfig{Engine: "tinyasr", Runner: exe}).Select("fa"); e == nil {
		t.Fatal("unconfigured tinyasr accepted")
	}
	old := Manifest{TranscriptEngine: "external"}
	if old.MatchesASR("external", cfg, "fa") {
		t.Fatal("legacy profile silently relabeled")
	}
	m := Manifest{TranscriptEngine: "external", TranscriptProvenance: &TranscriptProvenance{Variant: "tinyasr-multilingual", DetectedLanguage: "fa", ModelPack: "fa.tzf.gz"}}
	if !m.MatchesASR("external", cfg, "fa-IR") || m.MatchesASR("external", cfg, "en") || m.MatchesASR("whisper", cfg, "fa") {
		t.Fatal("cache provenance mismatch")
	}
}

func TestBrokenOptionalProfileRequiresExplicitAlternative(t *testing.T) {
	cfg := ASRConfig{SetupError: "setup verification failed"}
	if _, e := cfg.Select("fa"); e == nil {
		t.Fatal("automatic hidden Whisper fallback")
	}
	cfg.Engine = "whisper"
	if got, e := cfg.Select("fa"); e != nil || got != "whisper" {
		t.Fatal("explicit alternate rejected")
	}
}
