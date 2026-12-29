package lecture

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var speakerIDPattern = regexp.MustCompile(`^[0-9]{1,20}$`)

// SpeakerSummary reports archive metadata only, not voice recognition or verified identity.
type SpeakerSummary struct {
	Publisher string   `json:"publisher"`
	Roles     []string `json:"roles"`
	Streams   int      `json:"streams"`
}

func AudioFocus(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		value = "all"
	}
	if value == "all" || value == "hosts" || value == "presenters" {
		return value, nil
	}
	if strings.HasPrefix(value, "speaker:") && speakerIDPattern.MatchString(strings.TrimPrefix(value, "speaker:")) {
		return value, nil
	}
	return "", fmt.Errorf("audio_focus must be all, hosts, presenters, or speaker:<numeric publisher ID>")
}
func summarizeSpeakers(ss []audioStream) []SpeakerSummary {
	byID := map[string]*SpeakerSummary{}
	for _, s := range ss {
		if s.Publisher == "" {
			continue
		}
		item := byID[s.Publisher]
		if item == nil {
			item = &SpeakerSummary{Publisher: s.Publisher, Roles: []string{}}
			byID[s.Publisher] = item
		}
		item.Streams++
		role := s.Role
		if role == "" {
			role = "unknown"
		}
		present := false
		for _, r := range item.Roles {
			if r == role {
				present = true
			}
		}
		if !present {
			item.Roles = append(item.Roles, role)
		}
	}
	out := make([]SpeakerSummary, 0, len(byID))
	for _, item := range byID {
		sort.Strings(item.Roles)
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Publisher < out[j].Publisher })
	return out
}
func selectFocus(ss []audioStream, focus string) []audioStream {
	if focus == "all" {
		return ss
	}
	selected := []audioStream{}
	for _, s := range ss {
		host := s.Role == "owner" || s.Role == "host"
		if (focus == "hosts" && host) || (focus == "presenters" && (host || s.Role == "presenter")) || (s.Publisher != "" && focus == "speaker:"+s.Publisher) {
			selected = append(selected, s)
		}
	}
	return selected
}

// Re-mix from the original archive, preserving the timeline and original mixed audio.
func transcribeFocused(ctx context.Context, dir string, m *Manifest, o Options) ([]Segment, error) {
	focus, err := AudioFocus(o.AudioFocus)
	if err != nil {
		return nil, err
	}
	if focus == "all" {
		return transcribeWithProvenance(ctx, dir, m.Audio, o, m)
	}
	files, err := filesUnder(filepath.Join(dir, "raw"))
	if err != nil {
		return nil, fmt.Errorf("focused audio requires the original extracted archive")
	}
	ss, dur := streams(files)
	m.Speakers = summarizeSpeakers(ss)
	selected := selectFocus(ss, focus)
	if len(selected) == 0 {
		return nil, fmt.Errorf("no audio streams match audio_focus; use all or an available publisher ID")
	}
	tmp, err := os.MkdirTemp(dir, ".focus-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp)
	name, _, warnings, err := mixSelectedAudio(ctx, o.FFmpeg, selected, dur, tmp, "focused.wav")
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, fmt.Errorf("focused audio unavailable: %s", strings.Join(warnings, " "))
	}
	defer os.Remove(filepath.Join(tmp, name))
	rel, err := filepath.Rel(dir, filepath.Join(tmp, name))
	if err != nil {
		return nil, err
	}
	return transcribeWithProvenance(ctx, dir, rel, o, m)
}

func transcribeWithProvenance(ctx context.Context, dir, audio string, o Options, m *Manifest) ([]Segment, error) {
	var p TranscriptProvenance
	seg, e := transcribe(ctx, dir, audio, o, &p)
	if e == nil && len(seg) > 0 {
		m.TranscriptProvenance = &p
	}
	return seg, e
}
