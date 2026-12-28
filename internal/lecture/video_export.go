package lecture

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type previewFrame struct {
	timeMS int64
	image  string
	board  bool
}

func previewFrames(m Manifest) []previewFrame {
	frames := []previewFrame{}
	for _, b := range m.Boards {
		if b.Image != "" && b.TimeMS >= 0 && b.TimeMS < m.DurationMS {
			frames = append(frames, previewFrame{b.TimeMS, b.Image, true})
		}
	}
	for _, v := range m.Visuals {
		if v.Image != "" && v.TimeMS >= 0 && v.TimeMS < m.DurationMS {
			frames = append(frames, previewFrame{v.TimeMS, v.Image, false})
		}
	}
	sort.SliceStable(frames, func(i, j int) bool { return frames[i].timeMS < frames[j].timeMS })
	out := []previewFrame{}
	for _, f := range frames {
		if len(out) > 0 && out[len(out)-1].timeMS == f.timeMS {
			out[len(out)-1] = f
		} else {
			out = append(out, f)
		}
	}
	return out
}

func localPreviewSource(dir, rel, extension string) (string, error) {
	p := filepath.FromSlash(rel)
	if !filepath.IsLocal(p) || filepath.Ext(p) != extension {
		return "", fmt.Errorf("invalid local visual evidence path")
	}
	abs := filepath.Join(dir, p)
	info, e := os.Lstat(abs)
	if e != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 32<<20 {
		return "", fmt.Errorf("visual evidence file missing or invalid")
	}
	return abs, nil
}

func normalizePreviewFrame(ctx context.Context, exe, dir string, frame previewFrame, out string) (bool, error) {
	src, e := localPreviewSource(dir, frame.image, ".png")
	if e != nil {
		return false, e
	}
	render := func(p string) error {
		return exec.CommandContext(ctx, exe, "-nostdin", "-v", "error", "-y", "-i", p, "-vf", "scale=1280:720:force_original_aspect_ratio=decrease,pad=1280:720:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1", "-frames:v", "1", "-threads", "1", out).Run()
	}
	if frame.board {
		// SVG from our board renderer includes typeset text; a build without librsvg can fall back to strokes-only PNG.
		svg := strings.TrimSuffix(frame.image, ".png") + ".svg"
		if p, e := localPreviewSource(dir, svg, ".svg"); e == nil {
			if render(p) == nil {
				return true, nil
			}
		}
	}
	if e := render(src); e != nil {
		return false, fmt.Errorf("could not decode a visual evidence frame")
	}
	return !frame.board, nil
}

// ExportVideoPreview builds a local reconstruction from time-stamped evidence.
// This is intentionally not marketed as the original Adobe Connect moving video or layout.
func ExportVideoPreview(ctx context.Context, root, id, ffmpeg string) (MediaExport, error) {
	var out MediaExport
	dir, e := Dir(root, id)
	if e != nil {
		return out, e
	}
	m, e := LoadManifest(dir)
	if e != nil {
		return out, e
	}
	if m.DurationMS <= 0 || m.DurationMS > maxDurationMS {
		return out, fmt.Errorf("valid recording timeline required for MP4 preview")
	}
	frames := previewFrames(m)
	if len(frames) == 0 {
		return out, fmt.Errorf("no visual evidence available for MP4; export MP3/WAV or provide an authorized screen video")
	}
	if len(frames) > 2400 {
		return out, fmt.Errorf("too many visual frames for one preview; split the timeline or use original media")
	}
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	exe, e := exec.LookPath(ffmpeg)
	if e != nil {
		return out, fmt.Errorf("FFmpeg required for MP4 preview")
	}
	unlock, lockErr := lockArtifact(dir, ".export-preview.lock")
	if lockErr != nil {
		return MediaExport{}, fmt.Errorf("this media export is already running or locked: %w", lockErr)
	}
	defer unlock()
	if err := ctx.Err(); err != nil {
		return MediaExport{}, err
	}
	target := filepath.Join(dir, "lecture-evidence-preview.mp4")
	warning := "Reconstructed sampled visual evidence, not the original recording or exact room layout. Still frames are held until the next evidence timestamp. Board text rendering depends on FFmpeg SVG/font support; consult board text separately."
	if m.Audio == "" {
		warning += " No extracted audio; preview is silent."
	}
	out = MediaExport{Format: "mp4", Path: target, Kind: "sampled-evidence-preview", Warning: warning}
	if fi, e := os.Lstat(target); e == nil {
		if !fi.Mode().IsRegular() || fi.Size() == 0 {
			return MediaExport{}, fmt.Errorf("preview target is not a valid regular file")
		}
		out.Bytes = fi.Size()
		return out, nil
	} else if !os.IsNotExist(e) {
		return MediaExport{}, e
	}
	tmp, e := os.MkdirTemp(dir, ".video-preview-")
	if e != nil {
		return MediaExport{}, e
	}
	defer os.RemoveAll(tmp)
	if frames[0].timeMS > 0 {
		frames = append([]previewFrame{{timeMS: 0}}, frames...)
	}
	fallback := false
	var list strings.Builder
	for i, frame := range frames {
		if e = ctx.Err(); e != nil {
			return MediaExport{}, e
		}
		name := fmt.Sprintf("frame-%06d.png", i)
		p := filepath.Join(tmp, name)
		if frame.image == "" {
			f, e := os.Create(p)
			if e != nil {
				return MediaExport{}, e
			}
			e = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 1280, 720)))
			ce := f.Close()
			if e != nil {
				return MediaExport{}, e
			}
			if ce != nil {
				return MediaExport{}, ce
			}
		} else {
			rendered, e := normalizePreviewFrame(ctx, exe, dir, frame, p)
			if e != nil {
				return MediaExport{}, e
			}
			if !rendered {
				fallback = true
			}
		}
		end := m.DurationMS
		if i+1 < len(frames) {
			end = frames[i+1].timeMS
		}
		fmt.Fprintf(&list, "file '%s'\nduration %.3f\n", name, float64(end-frame.timeMS)/1000)
		if i == len(frames)-1 {
			fmt.Fprintf(&list, "file '%s'\n", name)
		}
	}
	concat := filepath.Join(tmp, "frames.txt")
	if e = os.WriteFile(concat, []byte(list.String()), 0600); e != nil {
		return MediaExport{}, e
	}
	args := []string{"-nostdin", "-v", "error", "-n", "-f", "concat", "-safe", "1", "-i", concat}
	audioPresent := m.Audio != ""
	if audioPresent {
		p, e := localPreviewSource(dir, m.Audio, ".wav")
		// Long lecture WAVs intentionally exceed the visual file size cap.
		if e != nil {
			rel := filepath.FromSlash(m.Audio)
			if !filepath.IsLocal(rel) || filepath.Ext(rel) != ".wav" {
				return MediaExport{}, fmt.Errorf("invalid audio evidence path")
			}
			p = filepath.Join(dir, rel)
			fi, e := os.Lstat(p)
			if e != nil || !fi.Mode().IsRegular() || fi.Size() <= 44 {
				return MediaExport{}, fmt.Errorf("audio evidence unavailable")
			}
		}
		args = append(args, "-i", p)
	}
	args = append(args, "-map", "0:v:0")
	if audioPresent {
		args = append(args, "-map", "1:a:0", "-c:a", "aac", "-b:a", "96k")
	} else {
		args = append(args, "-an")
	}
	part := filepath.Join(tmp, "preview.mp4")
	args = append(args, "-t", fmt.Sprintf("%.3f", float64(m.DurationMS)/1000), "-r", "2", "-c:v", "libx264", "-preset", "veryfast", "-crf", "22", "-pix_fmt", "yuv420p", "-movflags", "+faststart", part)
	if e = exec.CommandContext(ctx, exe, args...).Run(); e != nil {
		return MediaExport{}, fmt.Errorf("MP4 preview encoding failed; check FFmpeg H.264/AAC support")
	}
	fi, e := os.Stat(part)
	if e != nil || fi.Size() == 0 {
		return MediaExport{}, fmt.Errorf("MP4 preview missing or empty")
	}
	if e = os.Rename(part, target); e != nil {
		return MediaExport{}, e
	}
	out.Bytes = fi.Size()
	if fallback {
		out.Warning += " One or more boards used strokes-only PNG; typed text is available separately."
	}
	return out, nil
}
