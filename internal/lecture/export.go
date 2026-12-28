package lecture

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type MediaExport struct {
	Format  string `json:"format"`
	Path    string `json:"path"`
	Bytes   int64  `json:"bytes"`
	Kind    string `json:"kind"`
	Warning string `json:"warning"`
}

// ExportAudio creates a private local audio artifact, without running ASR or calling a model.
func ExportAudio(ctx context.Context, root, id, format, ffmpeg string) (MediaExport, error) {
	var out MediaExport
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "mp3" && format != "wav" {
		return out, fmt.Errorf("supported audio formats: mp3, wav")
	}
	dir, err := Dir(root, id)
	if err != nil {
		return out, err
	}
	m, err := LoadManifest(dir)
	if err != nil {
		return out, err
	}
	audio := filepath.FromSlash(m.Audio)
	if !filepath.IsLocal(audio) || filepath.Ext(audio) != ".wav" {
		return out, fmt.Errorf("no extracted WAV audio available; recover authorized audio before exporting")
	}
	src := filepath.Join(dir, audio)
	info, err := os.Lstat(src)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 44 {
		return out, fmt.Errorf("extracted WAV audio unavailable")
	}
	out = MediaExport{Format: format, Path: src, Bytes: info.Size(), Kind: "reconstructed-mixed-audio", Warning: "Reconstructed timeline audio; all recorded microphones may be included. Not a verified speaker-specific recording."}
	if format == "wav" {
		return out, nil
	}
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	exe, err := exec.LookPath(ffmpeg)
	if err != nil {
		return MediaExport{}, fmt.Errorf("FFmpeg required for MP3 export")
	}
	unlock, lockErr := lockArtifact(dir, ".export-mp3.lock")
	if lockErr != nil {
		return MediaExport{}, fmt.Errorf("this media export is already running or locked: %w", lockErr)
	}
	defer unlock()
	if err := ctx.Err(); err != nil {
		return MediaExport{}, err
	}
	target := filepath.Join(dir, "lecture.mp3")
	if fi, e := os.Lstat(target); e == nil {
		if !fi.Mode().IsRegular() || fi.Size() == 0 {
			return MediaExport{}, fmt.Errorf("MP3 target exists but is not a valid regular output")
		}
		out.Path = target
		out.Bytes = fi.Size()
		return out, nil
	} else if !os.IsNotExist(e) {
		return MediaExport{}, e
	}
	tmp, err := os.CreateTemp(dir, ".audio-*.mp3")
	if err != nil {
		return MediaExport{}, err
	}
	tmpPath := tmp.Name()
	if err = tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return MediaExport{}, err
	}
	defer os.Remove(tmpPath)
	cmd := exec.CommandContext(ctx, exe, "-nostdin", "-v", "error", "-y", "-i", src, "-map", "0:a:0", "-map_metadata", "-1", "-c:a", "libmp3lame", "-b:a", "96k", tmpPath)
	if err = cmd.Run(); err != nil {
		return MediaExport{}, fmt.Errorf("MP3 encoding failed; check FFmpeg audio encoder and input")
	}
	fi, err := os.Stat(tmpPath)
	if err != nil || fi.Size() == 0 {
		return MediaExport{}, fmt.Errorf("MP3 output missing or empty")
	}
	// Publish only a completed file to the lecture's private generated directory.
	if err = os.Rename(tmpPath, target); err != nil {
		return MediaExport{}, err
	}
	out.Path = target
	out.Bytes = fi.Size()
	return out, nil
}
