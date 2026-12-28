package lecture

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// SourceFingerprint identifies one recording without retaining its session token.
// URL query/fragment are deliberately excluded; local archives are keyed by bytes.
func SourceFingerprint(input string) (string, error) {
	h := sha256.New()
	if strings.HasPrefix(input, "https://") || strings.HasPrefix(input, "http://") {
		u, e := url.Parse(input)
		if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return "", fmt.Errorf("invalid authorized HTTPS recording URL")
		}
		p := path.Clean(u.Path)
		if i := strings.Index(p, "/output/"); i >= 0 {
			p = p[:i]
		}
		if p == "/" || p == "." || p == "" {
			return "", fmt.Errorf("recording path required")
		}
		io.WriteString(h, "adobe-connect:https://"+strings.ToLower(u.Host)+p)
	} else {
		f, e := os.Open(input)
		if e != nil {
			return "", e
		}
		defer f.Close()
		st, e := f.Stat()
		if e != nil {
			return "", e
		}
		if !st.Mode().IsRegular() || st.Size() > maxArchiveBytes {
			return "", fmt.Errorf("invalid local recording archive")
		}
		io.WriteString(h, "archive-zip:")
		if _, e = io.Copy(h, f); e != nil {
			return "", e
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func FindCached(root, input string) (Manifest, bool, error) {
	key, e := SourceFingerprint(input)
	if e != nil {
		return Manifest{}, false, e
	}
	entries, e := os.ReadDir(root)
	if os.IsNotExist(e) {
		return Manifest{}, false, nil
	}
	if e != nil {
		return Manifest{}, false, e
	}
	var best Manifest
	var newest time.Time
	for _, d := range entries {
		if !d.IsDir() || !ValidID(d.Name()) {
			continue
		}
		dir := filepath.Join(root, d.Name())
		m, e := LoadManifest(dir)
		if e != nil || m.ID != d.Name() || m.SourceFingerprint != key {
			continue
		}
		if m.Audio != "" {
			p := filepath.FromSlash(m.Audio)
			if !filepath.IsLocal(p) {
				continue
			}
			if info, e := os.Stat(filepath.Join(dir, p)); e != nil || !info.Mode().IsRegular() {
				continue
			}
		}
		fi, e := os.Stat(filepath.Join(dir, "manifest.json"))
		if e != nil {
			continue
		}
		if best.ID == "" || fi.ModTime().After(newest) {
			best = m
			newest = fi.ModTime()
		}
	}
	return best, best.ID != "", nil
}

type StageProgress struct {
	Stage           string `json:"stage"`
	ExpectedBytes   int64  `json:"expected_bytes,omitempty"`
	DownloadedBytes int64  `json:"downloaded_bytes,omitempty"`
}

func writeStage(dir, stage string, total int64) {
	b, _ := json.Marshal(StageProgress{Stage: stage, ExpectedBytes: total})
	// Best effort: progress is informational, never corrupt actual evidence.
	_ = writePrivateAtomic(filepath.Join(dir, "job-progress.json"), b)
}
func ReadStage(dir string) (StageProgress, error) {
	var p StageProgress
	b, e := readPrivateFile(filepath.Join(dir, "job-progress.json"))
	if e != nil {
		return p, e
	}
	if e = json.Unmarshal(b, &p); e != nil {
		return p, e
	}
	if p.Stage == "download" {
		if info, e := os.Stat(filepath.Join(dir, "source.zip")); e == nil {
			p.DownloadedBytes = info.Size()
		}
	}
	return p, nil
}

// LoadEvidenceManifest makes partial ASR evidence available while transcription runs.
func LoadEvidenceManifest(dir string) (Manifest, error) {
	m, e := LoadManifest(dir)
	if e != nil {
		return m, e
	}
	if len(m.Transcript) > 0 {
		m.TranscriptState = "complete"
		return m, nil
	}
	m.TranscriptState = "unavailable"
	p := asrEvidencePath(dir, "transcript.partial.json")
	info, statErr := os.Stat(p)
	if statErr != nil || !info.Mode().IsRegular() || info.Size() > 64<<20 {
		return m, nil
	}
	b, e := readPrivateFile(p)
	if e == nil {
		var segments []Segment
		if json.Unmarshal(b, &segments) == nil && len(segments) > 0 && validateSegments(segments, m.DurationMS) == nil {
			m.Transcript = segments
			m.TranscriptState = "partial"
		}
	}
	return m, nil
}

// Resolve only the most recent attempt. Old manifests without this pointer may still
// contain the legacy root-level checkpoint.
func asrEvidencePath(dir, name string) string {
	var attempt string
	if data, err := os.ReadFile(filepath.Join(dir, "asr-active.json")); err == nil {
		if json.Unmarshal(data, &attempt) == nil && strings.HasPrefix(attempt, ".asr-attempt-") && filepath.Base(attempt) == attempt {
			return filepath.Join(dir, attempt, name)
		}
		return filepath.Join(dir, ".invalid-asr-attempt", name)
	}
	return filepath.Join(dir, name)
}
func ReadASRProgress(dir string) (map[string]any, error) {
	p := asrEvidencePath(dir, "transcript.json.progress")
	info, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, fmt.Errorf("invalid ASR progress")
	}
	b, err := readPrivateFile(p)
	if err != nil {
		return nil, err
	}
	var progress map[string]any
	err = json.Unmarshal(b, &progress)
	return progress, err
}
