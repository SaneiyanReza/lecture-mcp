package lecture

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var idPattern = regexp.MustCompile("^[a-f0-9]{24}$")

func ValidID(id string) bool { return idPattern.MatchString(id) }
func DefaultRoot() string {
	d, e := os.UserCacheDir()
	if e != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "lecture-mcp")
}
func NewID() string {
	var b [12]byte
	_, e := rand.Read(b[:])
	if e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func Dir(root, id string) (string, error) {
	if !ValidID(id) {
		return "", errors.New("invalid lecture id")
	}
	return filepath.Join(root, id), nil
}
func Prepare(ctx context.Context, root string, o Options) (Manifest, error) {
	var m Manifest
	focus, e := AudioFocus(o.AudioFocus)
	if e != nil {
		return m, e
	}
	checkEngine := o.ASR.ExplicitPolicy(o.Language)
	engine := ""
	if !o.SkipTranscript {
		engine, e = o.ASR.Select(o.Language)
		if e != nil {
			return m, e
		}
		o.ASR.Engine = engine
	}
	if o.Input == "" {
		return m, errors.New("input is required")
	}
	key, e := SourceFingerprint(o.Input)
	if e != nil {
		return m, e
	}
	if !o.ForceRefresh && o.ScreenVideo == "" {
		cached, ok, e := FindCached(root, o.Input)
		if e != nil {
			return m, e
		}
		if ok {
			if !o.SkipTranscript && checkEngine && len(cached.Transcript) > 0 && !cached.MatchesASR(engine, o.ASR, o.Language) {
				return m, fmt.Errorf("cached transcript uses %s or another language/profile; transcribe the existing lecture with the requested engine and spoken language", cached.EvidenceEngine())
			}
			if !o.SkipTranscript && len(cached.Transcript) > 0 && o.AudioFocus != "" {
				old, _ := AudioFocus(cached.TranscriptFocus)
				if focus != old {
					return m, fmt.Errorf("cached transcript uses %s; use transcribe with requested audio focus", old)
				}
			}
			if !o.SkipTranscript && len(cached.Transcript) == 0 && cached.Audio != "" {
				return TranscribeExisting(ctx, root, cached.ID, o)
			}
			return cached, nil
		}
	}
	if o.ID == "" {
		o.ID = NewID()
	}
	dir, e := Dir(root, o.ID)
	if e != nil {
		return m, e
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		return m, e
	}
	if e = os.Mkdir(dir, 0700); e != nil {
		return m, e
	}
	complete := false
	defer func() {
		if !complete {
			writeStage(dir, "failed", 0)
		}
	}()
	m = Manifest{ID: o.ID, SourceFingerprint: key, Provider: "adobe-connect", Title: o.Title, Transcript: []Segment{}, Boards: []Board{}, Visuals: []VisualFrame{}, Slides: []Slide{}, Warnings: []string{}}
	if m.Title == "" {
		m.Title = "Untitled lecture"
	}
	writeStage(dir, "acquiring_archive", 0)
	source, e := sourceArchive(ctx, o.Input, dir)
	if e != nil {
		return m, e
	}
	raw := filepath.Join(dir, "raw")
	if e = os.Mkdir(raw, 0700); e != nil {
		return m, e
	}
	writeStage(dir, "extracting_archive", 0)
	if e = extractZIP(source, raw); e != nil {
		return m, e
	}
	files, e := filesUnder(raw)
	if e != nil {
		return m, e
	}
	writeStage(dir, "analyzing_whiteboards_and_slides", 0)
	boards, w, e := parseBoards(files, dir)
	if e != nil {
		return m, e
	}
	m.Boards = boards
	m.Warnings = append(m.Warnings, w...)
	for _, p := range files {
		ext := strings.ToLower(filepath.Ext(p))
		switch ext {
		case ".pdf", ".pptx", ".ppt", ".docx":
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return m, err
			}
			textPath, extractErr := extractSlideText(ctx, dir, p, len(m.Slides))
			if extractErr != nil {
				m.Warnings = append(m.Warnings, "One slide asset has unavailable text; original file retained.")
			}
			m.Slides = append(m.Slides, Slide{Name: filepath.Base(p), Path: filepath.ToSlash(rel), TextPath: textPath, Source: "embedded"})
		}
	}
	refs := discoverSlideReferences(files, m.Slides)
	if len(refs) > 0 {
		m.Slides = append(m.Slides, refs...)
		m.Warnings = append(m.Warnings, "Shared presentation/PDF references detected in the recording timeline, but original document bytes are absent from this archive. Supply authorized original slides to study their content.")
	}
	if len(m.Slides) == 0 {
		m.Warnings = append(m.Warnings, "No standalone PDF/Office slides or shared-document references detected.")
	}
	ss, _ := streams(files)
	m.Speakers = summarizeSpeakers(ss)
	writeStage(dir, "extracting_audio", 0)
	audio, dur, w, e := mixAudio(ctx, o.FFmpeg, files, dir)
	if e != nil {
		return m, e
	}
	m.Audio = audio
	m.DurationMS = dur
	m.Warnings = append(m.Warnings, w...)
	for _, b := range m.Boards {
		if b.TimeMS > m.DurationMS {
			m.DurationMS = b.TimeMS
		}
	}
	writeStage(dir, "extracting_screen_frames", 0)
	visuals, visualWarnings, e := extractVisualFrames(ctx, dir, files, o)
	if e != nil {
		return m, e
	}
	m.Visuals = visuals
	m.Warnings = append(m.Warnings, visualWarnings...)
	for _, v := range m.Visuals {
		if v.TimeMS > m.DurationMS {
			m.DurationMS = v.TimeMS
		}
	}
	if len(m.Visuals) == 0 {
		m.Warnings = append(m.Warnings, "No decodable shared-screen frame evidence. Supply an authorized screen recording or original slide files when necessary.")
	}
	// Lock before the manifest becomes visible to a different process that may attempt ASR.
	if !o.SkipTranscript && audio != "" {
		unlock, err := acquireTranscriptionLock(dir)
		if err != nil {
			return m, err
		}
		defer unlock()
	}
	// Preserve the extracted evidence even if speech recognition is unavailable.
	if e = SaveManifest(dir, m); e != nil {
		return m, e
	}
	if o.SkipTranscript {
		m.Warnings = append(m.Warnings, "Transcription explicitly skipped.")
	}
	if !o.SkipTranscript && audio != "" {
		writeStage(dir, "transcribing", 0)
		m.TranscriptFocus = focus
		m.TranscriptEngine = engine
		if e = SaveManifest(dir, m); e != nil {
			return m, e
		}
		segs, err := transcribeFocused(ctx, dir, &m, o)
		if err != nil {
			m.Warnings = append(m.Warnings, err.Error())
		} else {
			m.Transcript = segs
			if len(segs) == 0 {
				m.Warnings = append(m.Warnings, "No speech recognized.")
			}
		}
	}
	if len(m.Transcript) == 0 {
		m.Warnings = append(m.Warnings, "Transcript missing; do not infer professor statements or exam emphasis from audio.")
	}
	if e = SaveManifest(dir, m); e != nil {
		return m, e
	}
	if len(m.Transcript) > 0 {
		writeStage(dir, "complete", 0)
	} else {
		writeStage(dir, "partial", 0)
	}
	complete = true
	return m, nil
}

type Summary struct {
	TranscriptProvenance *TranscriptProvenance `json:"transcript_provenance,omitempty"`
	TranscriptEngine     string                `json:"transcript_engine,omitempty"`
	RecognitionCoverage  *RecognitionCoverage  `json:"recognition_coverage,omitempty"`
	Speakers             []SpeakerSummary      `json:"speakers,omitempty"`
	TranscriptFocus      string                `json:"transcript_focus,omitempty"`
	AudioAvailable       bool                  `json:"audio_available"`
	TranscriptState      string                `json:"transcript_state"`
	ScreenSnapshots      int                   `json:"screen_snapshots"`
	ID                   string                `json:"id"`
	Title                string                `json:"title"`
	DurationMS           int64                 `json:"duration_ms"`
	TranscriptSegments   int                   `json:"transcript_segments"`
	BoardSnapshots       int                   `json:"board_snapshots"`
	Slides               []Slide               `json:"slides"`
	Warnings             []string              `json:"warnings"`
	Directory            string                `json:"directory"`
}

func Describe(root string, m Manifest) Summary {
	dir, _ := Dir(root, m.ID)
	state := m.TranscriptState
	if state == "" {
		if len(m.Transcript) > 0 {
			state = "complete"
		} else {
			state = "unavailable"
		}
	}
	focus, _ := AudioFocus(m.TranscriptFocus)
	return Summary{TranscriptProvenance: m.TranscriptProvenance, TranscriptEngine: m.EvidenceEngine(), RecognitionCoverage: coverageOf(m), Speakers: m.Speakers, TranscriptFocus: focus, AudioAvailable: m.Audio != "", TranscriptState: state, ScreenSnapshots: len(m.Visuals), ID: m.ID, Title: m.Title, DurationMS: m.DurationMS, TranscriptSegments: len(m.Transcript), BoardSnapshots: len(m.Boards), Slides: m.Slides, Warnings: m.Warnings, Directory: dir}
}

type Chunk struct {
	TranscriptProvenance       *TranscriptProvenance `json:"transcript_provenance,omitempty"`
	TranscriptEngine           string                `json:"transcript_engine,omitempty"`
	TranscriptFocus            string                `json:"transcript_focus"`
	TranscriptState            string                `json:"transcript_state"`
	TranscriptAvailableUntilMS int64                 `json:"transcript_available_until_ms"`
	Visuals                    []VisualFrame         `json:"visuals"`
	ID                         string                `json:"id"`
	StartMS                    int64                 `json:"start_ms"`
	EndMS                      int64                 `json:"end_ms"`
	NextMS                     *int64                `json:"next_ms,omitempty"`
	Transcript                 []Segment             `json:"transcript"`
	Boards                     []Board               `json:"boards"`
}

func Content(m Manifest, start, window int64) (Chunk, error) {
	if start < 0 || window <= 0 || window > 600000 || start > m.DurationMS {
		return Chunk{}, fmt.Errorf("invalid time range; window must be 1..600000 ms")
	}
	end := start + window
	if end > m.DurationMS {
		end = m.DurationMS
	}
	c := Chunk{ID: m.ID, StartMS: start, EndMS: end, Transcript: []Segment{}, Boards: []Board{}, Visuals: []VisualFrame{}}
	c.TranscriptEngine = m.EvidenceEngine()
	c.TranscriptProvenance = m.TranscriptProvenance
	c.TranscriptFocus, _ = AudioFocus(m.TranscriptFocus)
	c.TranscriptState = m.TranscriptState
	if c.TranscriptState == "" {
		if len(m.Transcript) > 0 {
			c.TranscriptState = "complete"
		} else {
			c.TranscriptState = "unavailable"
		}
	}
	if c.TranscriptState == "complete" {
		c.TranscriptAvailableUntilMS = m.DurationMS
	} else if len(m.Transcript) > 0 {
		c.TranscriptAvailableUntilMS = m.Transcript[len(m.Transcript)-1].EndMS
	}
	for _, s := range m.Transcript {
		if s.EndMS >= start && s.StartMS <= end {
			c.Transcript = append(c.Transcript, s)
		}
	}
	for _, b := range m.Boards {
		if b.TimeMS >= start && b.TimeMS <= end {
			c.Boards = append(c.Boards, b)
		}
	}
	for _, v := range m.Visuals {
		if v.TimeMS >= start && v.TimeMS <= end {
			c.Visuals = append(c.Visuals, v)
		}
	}
	if end < m.DurationMS {
		c.NextMS = &end
	}
	return c, nil
}
func TranscribeExisting(ctx context.Context, root, id string, o Options) (Manifest, error) {
	dir, e := Dir(root, id)
	if e != nil {
		return Manifest{}, e
	}
	m, e := LoadManifest(dir)
	if e != nil {
		return m, e
	}
	unlock, e := acquireTranscriptionLock(dir)
	if e != nil {
		return m, e
	}
	defer unlock()
	// Reload after acquiring: another process may have completed ASR since the first read.
	m, e = LoadManifest(dir)
	if e != nil {
		return m, e
	}
	engine, e := o.ASR.Select(o.Language)
	if e != nil {
		return m, e
	}
	o.ASR.Engine = engine
	focus, e := AudioFocus(o.AudioFocus)
	if e != nil {
		return m, e
	}
	if o.AudioFocus == "" && m.TranscriptFocus != "" {
		focus, _ = AudioFocus(m.TranscriptFocus)
		o.AudioFocus = focus
	}
	// Do not relabel a previous successful transcript when a new attempt fails.
	if len(m.Transcript) == 0 {
		_ = os.Remove(filepath.Join(dir, "transcript.partial.json"))
		_ = os.Remove(filepath.Join(dir, "asr-active.json"))
		m.TranscriptFocus = focus
		m.TranscriptEngine = engine
		if e = SaveManifest(dir, m); e != nil {
			return m, e
		}
	}
	writeStage(dir, "transcribing", 0)
	finished := false
	defer func() {
		if !finished {
			writeStage(dir, "transcription_failed", 0)
		}
	}()
	seg, e := transcribeFocused(ctx, dir, &m, o)
	if e != nil {
		return m, e
	}
	if len(seg) == 0 && len(m.Transcript) > 0 {
		return m, fmt.Errorf("new transcription found no speech; previous transcript retained")
	}
	m.Transcript = seg
	m.TranscriptEngine = engine
	m.TranscriptFocus = focus
	var warnings []string
	for _, w := range m.Warnings {
		if !strings.HasPrefix(w, "Transcript missing") && !strings.HasPrefix(w, "Transcription explicitly") && !strings.Contains(w, "transcription failed") && !strings.Contains(w, "uv is required") {
			warnings = append(warnings, w)
		}
	}
	m.Warnings = warnings
	if len(seg) == 0 {
		m.Warnings = append(m.Warnings, "No speech recognized.")
	}
	if e = SaveManifest(dir, m); e != nil {
		return m, e
	}
	if len(seg) > 0 {
		writeStage(dir, "complete", 0)
	} else {
		writeStage(dir, "partial", 0)
	}
	finished = true
	return m, nil
}
