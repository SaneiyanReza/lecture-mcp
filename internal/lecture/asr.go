package lecture

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ASRConfig is operator-owned local configuration, never a command supplied by an MCP request.
// The optional external executable implements the documented generic file-based protocol.
type ASRConfig struct {
	Engine         string
	Runner         string
	RunnerScript   string
	Model          string
	WhisperPython  string
	Offline        bool
	PreferExternal bool   // operator-configured multilingual runner, including unknown languages
	SetupError     string // local verified-profile error; media-only work can still proceed
}

func (c ASRConfig) Select(language string) (string, error) {
	if c.RunnerScript != "" && c.Runner == "" {
		return "", fmt.Errorf("external ASR script needs an operator-configured runner")
	}
	engine := strings.ToLower(strings.TrimSpace(c.Engine))
	if c.SetupError != "" && engine != "whisper" {
		return "", fmt.Errorf("%s", c.SetupError)
	}
	if c.PreferExternal && engine != "whisper" && (c.Runner == "" || c.RunnerScript == "") {
		return "", fmt.Errorf("multilingual ASR requires verified local runner configuration")
	}
	if engine == "" || engine == "auto" {
		engine = "whisper"
		lang := strings.ToLower(strings.TrimSpace(language))
		if c.Runner != "" && (c.PreferExternal || lang == "fa" || lang == "fa-ir") {
			engine = "external"
		}
	}
	if engine == "tinyasr" {
		if !c.PreferExternal || c.RunnerScript == "" {
			return "", fmt.Errorf("multilingual TinyASR is not configured; run setup tinyasr --multilingual")
		}
		engine = "external"
	}
	switch engine {
	case "whisper":
		return engine, nil
	case "external":
		if !filepath.IsAbs(c.Runner) {
			return "", fmt.Errorf("external ASR requires an operator-configured absolute --asr-runner executable path")
		}
		if c.RunnerScript != "" && !filepath.IsAbs(c.RunnerScript) {
			return "", fmt.Errorf("external ASR script must be an operator-configured absolute local path")
		}
		if c.Model != "" && !filepath.IsAbs(c.Model) {
			return "", fmt.Errorf("external ASR model must be an absolute local path")
		}
		return engine, nil
	default:
		return "", fmt.Errorf("asr_engine must be auto, tinyasr, whisper, or external")
	}
}

// An unspecified language/auto engine must not force the user to retranscribe completed
// cached evidence merely to open it. Explicit language or explicit engine chooses a policy.
func (c ASRConfig) ExplicitPolicy(language string) bool {
	e := strings.ToLower(strings.TrimSpace(c.Engine))
	lang := strings.ToLower(strings.TrimSpace(language))
	return e != "" && e != "auto" || lang != "" && lang != "auto"
}

func (m Manifest) EvidenceEngine() string {
	if m.TranscriptEngine != "" {
		return m.TranscriptEngine
	}
	if len(m.Transcript) > 0 {
		return "whisper"
	} // manifests predating external engines were Whisper-only
	return ""
}

func (c ASRConfig) executable() (string, error) {
	if !filepath.IsAbs(c.Runner) {
		return "", fmt.Errorf("external ASR executable must be configured by the operator")
	}
	exe, e := exec.LookPath(c.Runner)
	if e != nil {
		return "", fmt.Errorf("configured external ASR executable unavailable")
	}
	if c.RunnerScript != "" {
		info, err := os.Stat(c.RunnerScript)
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("configured external ASR script unavailable")
		}
	}
	if c.Model != "" {
		info, e := os.Stat(c.Model)
		if e != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
			return "", fmt.Errorf("configured external ASR model path unavailable")
		}
	}
	return exe, nil
}

// Do not hand unrelated credentials or API keys to a configured third-party executable.
// A local executable is trusted by the operator and is not an OS sandbox.
func externalEnv(env []string) []string {
	allowed := map[string]bool{"PATH": true, "SYSTEMROOT": true, "WINDIR": true, "TEMP": true, "TMP": true, "TMPDIR": true, "LANG": true, "LC_ALL": true, "LECTURE_ASR_THREADS": true, "LECTURE_ASR_BEAM": true}
	out := []string{"DO_NOT_TRACK=1"}
	for _, entry := range env {
		name, _, ok := strings.Cut(entry, "=")
		if ok && allowed[strings.ToUpper(name)] {
			out = append(out, entry)
		}
	}
	return out
}
func (c ASRConfig) args(input, output, partial, progress, lang string) []string {
	a := []string{"--input", input, "--output", output, "--language", lang, "--partial-path", partial, "--progress-path", progress}
	if c.RunnerScript != "" {
		a = append([]string{c.RunnerScript}, a...)
	}
	if c.Model != "" {
		a = append(a, "--model", c.Model)
	}
	return a
}

// Check the canonical local WAV without loading lecture audio into memory. Handle RIFF chunks
// (including optional metadata) and enforce actual file boundaries.
func waveDurationMS(path string) (int64, error) {
	f, e := os.Open(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return 0, e
	}
	var header [12]byte
	if _, e = io.ReadFull(f, header[:]); e != nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
		return 0, fmt.Errorf("invalid PCM WAV")
	}
	var validFormat bool
	for i := 0; i < 64; i++ {
		var h [8]byte
		if _, e = io.ReadFull(f, h[:]); e != nil {
			return 0, fmt.Errorf("WAV data chunk missing")
		}
		size := int64(binary.LittleEndian.Uint32(h[4:]))
		pos, e := f.Seek(0, io.SeekCurrent)
		if e != nil || size > info.Size()-pos {
			return 0, fmt.Errorf("truncated WAV chunk")
		}
		switch string(h[:4]) {
		case "fmt ":
			if size < 16 {
				return 0, fmt.Errorf("invalid WAV format")
			}
			var fmtData [16]byte
			if _, e = io.ReadFull(f, fmtData[:]); e != nil {
				return 0, e
			}
			if binary.LittleEndian.Uint16(fmtData[0:2]) != 1 || binary.LittleEndian.Uint16(fmtData[2:4]) != 1 || binary.LittleEndian.Uint32(fmtData[4:8]) != 16000 || binary.LittleEndian.Uint16(fmtData[14:16]) != 16 {
				return 0, fmt.Errorf("expected 16 kHz mono 16-bit PCM WAV")
			}
			validFormat = true
		case "data":
			if !validFormat || size%2 != 0 {
				return 0, fmt.Errorf("invalid WAV data format")
			}
			return size * 1000 / (16000 * 2), nil
		}
		if _, e = f.Seek(pos+size+(size&1), io.SeekStart); e != nil {
			return 0, e
		}
	}
	return 0, fmt.Errorf("WAV header too complex")
}

func validateSegments(segments []Segment, duration int64) error {
	var previous int64
	for i, s := range segments {
		if strings.TrimSpace(s.Text) == "" || s.StartMS < 0 || s.EndMS <= s.StartMS || s.EndMS > duration || i > 0 && s.StartMS < previous {
			return fmt.Errorf("ASR segment %d has invalid text or timestamps", i)
		}
		previous = s.StartMS
	}
	return nil
}

// A specific engine/language request must not relabel or silently return different cached evidence.
// A plain unspecified/auto request still reuses an existing completed transcript.
func (m Manifest) MatchesASR(engine string, cfg ASRConfig, language string) bool {
	if m.EvidenceEngine() != engine {
		return false
	}
	if engine == "external" && cfg.PreferExternal && (m.TranscriptProvenance == nil || m.TranscriptProvenance.Variant != "tinyasr-multilingual") {
		return false
	}
	requested := strings.ToLower(strings.TrimSpace(language))
	if requested == "" || requested == "auto" || m.TranscriptProvenance == nil {
		return true
	}
	prior := strings.ToLower(strings.TrimSpace(m.TranscriptProvenance.DetectedLanguage))
	if prior == "" {
		prior = strings.ToLower(strings.TrimSpace(m.TranscriptProvenance.RequestedLanguage))
	}
	if prior == "" || prior == "auto" {
		return true
	}
	if prior == requested {
		return true
	}
	// Accept locale aliases only when the canonical prior language is the requested base.
	base, region, ok := strings.Cut(requested, "-")
	return ok && len(region) == 2 && prior == base
}
