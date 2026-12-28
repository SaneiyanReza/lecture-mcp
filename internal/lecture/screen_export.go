package lecture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var ErrNoScreenMedia = errors.New("no usable original screen-share media")
var ErrUncertainScreenTiming = errors.New("multiple screen-share streams lack reliable timeline offsets")

const maxScreenExportStreams = 16

type timedScreen struct {
	screenStream
	DurationMS int64
}

func ffprobeFor(ffmpeg string) (string, error) {
	// A user may configure an absolute FFmpeg path instead of putting binaries on PATH.
	base := filepath.Base(ffmpeg)
	if strings.EqualFold(base, "ffmpeg") || strings.EqualFold(base, "ffmpeg.exe") {
		name := "ffprobe"
		if strings.HasSuffix(strings.ToLower(base), ".exe") {
			name += ".exe"
		}
		if p := filepath.Join(filepath.Dir(ffmpeg), name); filepath.IsAbs(p) {
			if info, e := os.Stat(p); e == nil && info.Mode().IsRegular() {
				return p, nil
			}
		}
	}
	p, e := exec.LookPath("ffprobe")
	if e != nil {
		return "", fmt.Errorf("ffprobe required for original screen-motion export; use preview mode if unavailable")
	}
	return p, nil
}

func screenDuration(ctx context.Context, probe, path string) (int64, error) {
	// Force the FLV demuxer and local protocols, so malformed archive entries cannot be interpreted as network playlists.
	args := []string{"-v", "error", "-protocol_whitelist", "file,pipe", "-f", "flv", "-select_streams", "v:0", "-show_entries", "stream=duration:format=duration", "-of", "json", path}
	b, e := exec.CommandContext(ctx, probe, args...).Output()
	if e != nil {
		return 0, e
	}
	var data struct {
		Streams []struct {
			Duration string `json:"duration"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if e = json.Unmarshal(b, &data); e != nil || len(data.Streams) == 0 {
		return 0, fmt.Errorf("no decodable screen video stream")
	}
	for _, value := range []string{data.Streams[0].Duration, data.Format.Duration} {
		seconds, e := strconv.ParseFloat(value, 64)
		if e == nil && !math.IsNaN(seconds) && !math.IsInf(seconds, 0) && seconds > 0 && seconds <= float64(maxDurationMS)/1000 {
			return int64(math.Ceil(seconds * 1000)), nil
		}
	}
	return 0, fmt.Errorf("screen media duration unavailable or outside limit")
}

func originalScreenStreams(ctx context.Context, dir, probe string) ([]timedScreen, int, error) {
	raw := filepath.Join(dir, "raw")
	files, e := filesUnder(raw)
	if os.IsNotExist(e) {
		return nil, 0, ErrNoScreenMedia
	}
	if e != nil {
		return nil, 0, e
	}
	streams, _ := screenStreams(files)
	if len(streams) == 0 {
		return nil, 0, ErrNoScreenMedia
	}
	if len(streams) > maxScreenExportStreams {
		return nil, 0, fmt.Errorf("too many original screen streams for one export (%d > %d)", len(streams), maxScreenExportStreams)
	}
	for _, s := range streams {
		if len(streams) > 1 && s.Source == "archive-screen-share-untimed" {
			return nil, 0, ErrUncertainScreenTiming
		}
	}
	result := []timedScreen{}
	skipped := 0
	for _, s := range streams {
		if e = ctx.Err(); e != nil {
			return nil, skipped, e
		}
		if s.StartMS < 0 || s.StartMS >= maxDurationMS || !strings.EqualFold(filepath.Ext(s.Path), ".flv") {
			skipped++
			continue
		}
		fi, e := os.Lstat(s.Path)
		if e != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
			skipped++
			continue
		}
		d, e := screenDuration(ctx, probe, s.Path)
		if e != nil || s.StartMS+d > maxDurationMS {
			skipped++
			continue
		}
		result = append(result, timedScreen{screenStream: s, DurationMS: d})
	}
	if len(result) == 0 {
		return nil, skipped, ErrNoScreenMedia
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].StartMS == result[j].StartMS {
			return result[i].Path < result[j].Path
		}
		return result[i].StartMS < result[j].StartMS
	})
	return result, skipped, nil
}

// ExportScreenVideo retains moving screen content, not sampled stills. Adobe room layout,
// participant webcam compositing and unseen whiteboards cannot be inferred from screen streams.
func ExportScreenVideo(ctx context.Context, root, id, ffmpeg string) (MediaExport, error) {
	var out MediaExport
	dir, e := Dir(root, id)
	if e != nil {
		return out, e
	}
	m, e := LoadManifest(dir)
	if e != nil {
		return out, e
	}
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	exe, e := exec.LookPath(ffmpeg)
	if e != nil {
		return out, fmt.Errorf("FFmpeg required for original screen-motion export")
	}
	// Check raw evidence before requiring ffprobe, allowing board-only auto mode to choose preview.
	rawFiles, e := filesUnder(filepath.Join(dir, "raw"))
	if os.IsNotExist(e) {
		return out, ErrNoScreenMedia
	}
	if e != nil {
		return out, e
	}
	rawScreens, _ := screenStreams(rawFiles)
	if len(rawScreens) == 0 {
		return out, ErrNoScreenMedia
	}
	probe, e := ffprobeFor(exe)
	if e != nil {
		return out, e
	}
	streams, skipped, e := originalScreenStreams(ctx, dir, probe)
	if e != nil {
		return out, e
	}
	duration := m.DurationMS
	for _, s := range streams {
		if end := s.StartMS + s.DurationMS; end > duration {
			duration = end
		}
	}
	if duration <= 0 || duration > maxDurationMS {
		return out, fmt.Errorf("screen recording exceeds supported duration")
	}
	warning := "Private MP4 reconstructed from original moving screen-share streams, normalized to 1280x720 at 15 fps. Other room visuals are not reconstructed; uncovered periods are black. Where timed shares overlap, the latest start takes priority."
	if len(streams) == 1 && streams[0].Source == "archive-screen-share-untimed" {
		warning += " No timeline event was available; screen begins at its own zero; audio synchronization is uncertain."
	}
	if skipped > 0 {
		warning += fmt.Sprintf(" %d screen stream(s) unavailable or undecodable; their content is missing.", skipped)
	}
	audioPresent := m.Audio != ""
	if !audioPresent {
		warning += " No extracted audio; video is silent."
	}
	unlock, lockErr := lockArtifact(dir, ".export-screen.lock")
	if lockErr != nil {
		return MediaExport{}, fmt.Errorf("this media export is already running or locked: %w", lockErr)
	}
	defer unlock()
	if err := ctx.Err(); err != nil {
		return MediaExport{}, err
	}
	target := filepath.Join(dir, "lecture-screen-motion.mp4")
	out = MediaExport{Format: "mp4", Path: target, Kind: "screen-motion-reconstruction", Warning: warning}
	if fi, e := os.Lstat(target); e == nil {
		if !fi.Mode().IsRegular() || fi.Size() == 0 {
			return MediaExport{}, fmt.Errorf("screen export target is not a valid regular file")
		}
		out.Bytes = fi.Size()
		return out, nil
	} else if !os.IsNotExist(e) {
		return MediaExport{}, e
	}
	tmp, e := os.MkdirTemp(dir, ".screen-motion-")
	if e != nil {
		return MediaExport{}, e
	}
	defer os.RemoveAll(tmp)
	// A finite 15fps black canvas preserves the lecture timeline even across screen-share gaps.
	args := []string{"-nostdin", "-v", "error", "-n", "-filter_complex_threads", "2", "-f", "lavfi", "-i", fmt.Sprintf("color=c=black:s=1280x720:r=15:d=%.3f", float64(duration)/1000)}
	var filters []string
	base := "0:v"
	for i, s := range streams {
		input := i + 1
		args = append(args, "-threads", "2", "-protocol_whitelist", "file,pipe", "-f", "flv", "-i", s.Path)
		start := float64(s.StartMS) / 1000
		end := float64(s.StartMS+s.DurationMS) / 1000
		video := fmt.Sprintf("screen%d", i)
		next := fmt.Sprintf("mix%d", i)
		filters = append(filters, fmt.Sprintf("[%d:v:0]setpts=PTS-STARTPTS,fps=15,scale=1280:720:force_original_aspect_ratio=decrease,pad=1280:720:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1,setpts=PTS+%.3f/TB[%s]", input, start, video))
		filters = append(filters, fmt.Sprintf("[%s][%s]overlay=eof_action=pass:repeatlast=0:enable='gte(t,%.3f)*lt(t,%.3f)'[%s]", base, video, start, end, next))
		base = next
	}
	if audioPresent {
		rel := filepath.FromSlash(m.Audio)
		if !filepath.IsLocal(rel) || filepath.Ext(rel) != ".wav" {
			return MediaExport{}, fmt.Errorf("invalid audio evidence path")
		}
		p := filepath.Join(dir, rel)
		fi, e := os.Lstat(p)
		if e != nil || !fi.Mode().IsRegular() || fi.Size() <= 44 {
			return MediaExport{}, fmt.Errorf("audio evidence unavailable")
		}
		args = append(args, "-protocol_whitelist", "file,pipe", "-f", "wav", "-i", p)
	}
	args = append(args, "-filter_complex", strings.Join(filters, ";"), "-map", "["+base+"]")
	if audioPresent {
		args = append(args, "-map", fmt.Sprintf("%d:a:0", len(streams)+1), "-c:a", "aac", "-b:a", "96k")
	} else {
		args = append(args, "-an")
	}
	part := filepath.Join(tmp, "screen.mp4")
	args = append(args, "-t", fmt.Sprintf("%.3f", float64(duration)/1000), "-c:v", "libx264", "-preset", "veryfast", "-crf", "22", "-threads", "4", "-pix_fmt", "yuv420p", "-movflags", "+faststart", part)
	if e = exec.CommandContext(ctx, exe, args...).Run(); e != nil {
		if ctx.Err() != nil {
			return MediaExport{}, ctx.Err()
		}
		return MediaExport{}, fmt.Errorf("screen motion encoding failed; check FFmpeg H.264/AAC support or choose preview mode")
	}
	fi, e := os.Stat(part)
	if e != nil || fi.Size() == 0 {
		return MediaExport{}, fmt.Errorf("screen video export missing or empty")
	}
	if e = os.Rename(part, target); e != nil {
		return MediaExport{}, e
	}
	out.Bytes = fi.Size()
	return out, nil
}

func ExportVideo(ctx context.Context, root, id, ffmpeg, mode string) (MediaExport, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "auto":
		out, e := ExportScreenVideo(ctx, root, id, ffmpeg)
		if e == nil {
			return out, nil
		}
		if !errors.Is(e, ErrNoScreenMedia) && !errors.Is(e, ErrUncertainScreenTiming) {
			return MediaExport{}, e
		}
		preview, pe := ExportVideoPreview(ctx, root, id, ffmpeg)
		if pe != nil {
			return MediaExport{}, fmt.Errorf("%v; preview unavailable: %w", e, pe)
		}
		preview.Warning = fmt.Sprintf("Original screen-motion export unavailable (%v). %s", e, preview.Warning)
		return preview, nil
	case "screen":
		return ExportScreenVideo(ctx, root, id, ffmpeg)
	case "preview":
		return ExportVideoPreview(ctx, root, id, ffmpeg)
	default:
		return MediaExport{}, fmt.Errorf("video mode must be auto, screen, or preview")
	}
}
