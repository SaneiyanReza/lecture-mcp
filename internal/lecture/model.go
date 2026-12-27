package lecture

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Segment struct {
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
	Text    string `json:"text"`
}
type Board struct {
	Index  int      `json:"index"`
	Page   string   `json:"page"`
	TimeMS int64    `json:"time_ms"`
	Text   []string `json:"text,omitempty"`
	Image  string   `json:"image,omitempty"`
}
type VisualFrame struct {
	Index  int    `json:"index"`
	TimeMS int64  `json:"time_ms"`
	Source string `json:"source"`
	Image  string `json:"image"`
}
type Slide struct {
	Source   string `json:"source,omitempty"`
	StartMS  int64  `json:"start_ms,omitempty"`
	TextPath string `json:"text_path,omitempty"`
	Name     string `json:"name"`
	Path     string `json:"path"`
}
type Manifest struct {
	SourceFingerprint string        `json:"source_fingerprint,omitempty"`
	TranscriptState   string        `json:"transcript_state,omitempty"`
	Visuals           []VisualFrame `json:"visuals"`
	ID                string        `json:"id"`
	Provider          string        `json:"provider"`
	Title             string        `json:"title"`
	DurationMS        int64         `json:"duration_ms"`
	Transcript        []Segment     `json:"transcript"`
	Boards            []Board       `json:"boards"`
	Slides            []Slide       `json:"slides"`
	Warnings          []string      `json:"warnings"`
	Audio             string        `json:"audio,omitempty"`
}
type Options struct {
	ForceRefresh   bool
	ScreenVideo    string
	ScreenStartMS  int64
	Input          string
	ID             string
	Title          string
	Language       string
	FFmpeg         string
	FFprobe        string
	Transcriber    string
	Model          string
	SkipTranscript bool
}

func SaveManifest(dir string, m Manifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600)
}
func LoadManifest(dir string) (Manifest, error) {
	var m Manifest
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return m, err
	}
	err = json.Unmarshal(b, &m)
	return m, err
}
