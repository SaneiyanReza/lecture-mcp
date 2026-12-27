package lecture

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type screenStream struct {
	Path    string
	StartMS int64
	Source  string
}

func screenName(s string) bool {
	n := strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(s))
	return strings.Contains(n, "screenshare") || strings.Contains(n, "desktopshare") || strings.HasPrefix(n, "screen") || n == "desktop"
}
func screenStreams(files []string) ([]screenStream, []string) {
	paths := map[string]string{}
	var main string
	for _, p := range files {
		n := strings.ToLower(filepath.Base(p))
		paths[n] = p
		if n == "mainstream.xml" {
			main = p
		}
	}
	seen := map[string]bool{}
	var ss []screenStream
	var w []string
	if main != "" {
		r, e := parseXML(main)
		if e == nil {
			r.walk("Message", func(m *node) {
				if m.child("String").value() != "streamAdded" {
					return
				}
				m.walk("Object", func(o *node) {
					name := strings.ToLower(filepath.Base(o.field("streamName")))
					if name == "" || name == "." {
						return
					}
					if !screenName(name) && !screenName(o.field("streamType")) && !screenName(o.field("streamId")) {
						return
					}
					if filepath.Ext(name) == "" {
						name += ".flv"
					}
					if seen[name] {
						return
					}
					seen[name] = true
					p := paths[name]
					if p == "" {
						w = append(w, "Screen-share stream referenced but its media file is missing.")
						return
					}
					t := int64(o.num("startTime", float64(m.millis())))
					if t < 0 {
						t = 0
					}
					ss = append(ss, screenStream{p, t, "archive-screen-share"})
				})
			})
		}
	}
	for name, p := range paths {
		if !seen[name] && strings.HasSuffix(name, ".flv") && screenName(name) {
			ss = append(ss, screenStream{p, 0, "archive-screen-share-untimed"})
			w = append(w, "Screen-share file lacked a timeline event; timestamps are relative to its start.")
		}
	}
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].StartMS < ss[j].StartMS })
	return ss, w
}

var ptsRegex = regexp.MustCompile("pts_time:([0-9eE+.-]+)")

const maxVisualFrames = 1200

func extractVisualFrames(ctx context.Context, dir string, files []string, o Options) ([]VisualFrame, []string, error) {
	ss, w := screenStreams(files)
	if o.ScreenVideo != "" {
		if o.ScreenStartMS < 0 || o.ScreenStartMS > maxDurationMS {
			return nil, nil, fmt.Errorf("invalid screen video offset")
		}
		p, e := filepath.Abs(o.ScreenVideo)
		if e != nil {
			return nil, nil, e
		}
		info, e := os.Stat(p)
		if e != nil || !info.Mode().IsRegular() {
			return nil, nil, fmt.Errorf("screen video must be an authorized local video file")
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".mp4", ".mkv", ".webm", ".flv", ".mov":
		default:
			return nil, nil, fmt.Errorf("unsupported screen video container")
		}
		ss = append(ss, screenStream{p, o.ScreenStartMS, "user-supplied-screen-video"})
	}
	if len(ss) == 0 {
		return []VisualFrame{}, w, nil
	}
	ff := o.FFmpeg
	if ff == "" {
		ff = "ffmpeg"
	}
	exe, e := exec.LookPath(ff)
	if e != nil {
		return nil, append(w, "FFmpeg unavailable: screen-share media not decoded."), nil
	}
	var frames []VisualFrame
	for i, s := range ss {
		if len(frames) >= maxVisualFrames {
			w = append(w, "Screen-share frame limit reached; visual coverage is partial.")
			break
		}
		if e = ctx.Err(); e != nil {
			return nil, w, e
		}
		if s.StartMS > maxDurationMS {
			w = append(w, "Screen-share stream time outside supported duration.")
			continue
		}
		sub := filepath.Join("visuals", fmt.Sprintf("screen-%03d", i))
		folder := filepath.Join(dir, sub)
		if e = os.MkdirAll(folder, 0700); e != nil {
			return nil, w, e
		}
		limit := maxVisualFrames - len(frames)
		// Preserve source PTS relative to stream start; sample changes and at least every 15s.
		filter := "setpts=PTS-STARTPTS,select='isnan(prev_selected_t)+gt(scene,0.18)+gte(t-prev_selected_t,15)',showinfo,scale='min(1600,iw)':-2"
		cmd := exec.CommandContext(ctx, exe, "-nostdin", "-n", "-loglevel", "info", "-i", s.Path, "-an", "-map", "0:v:0", "-vf", filter, "-fps_mode", "vfr", "-frames:v", strconv.Itoa(limit), filepath.Join(folder, "frame-%06d.png"))
		var log bytes.Buffer
		cmd.Stdout = io.Discard
		cmd.Stderr = &log
		runErr := cmd.Run()
		entries, e := os.ReadDir(folder)
		if e != nil {
			return nil, w, e
		}
		var images []string
		for _, f := range entries {
			if !f.IsDir() && strings.HasSuffix(f.Name(), ".png") {
				images = append(images, f.Name())
			}
		}
		if len(images) == 0 {
			w = append(w, "Recognized screen-share media could not be decoded; supply an authorized MP4 recording if available.")
			continue
		}
		if runErr != nil {
			w = append(w, "Screen-share decoding returned partial frames; some visual content may be missing.")
		}
		matches := ptsRegex.FindAllStringSubmatch(log.String(), -1)
		if len(matches) < len(images) {
			w = append(w, "Some screen frame timestamps are approximate.")
		}
		if len(images) == limit {
			w = append(w, "Screen-share frame limit reached; visual coverage may be partial.")
		}
		var prev [32]byte
		var hasPrev bool
		for j, name := range images {
			p := filepath.Join(folder, name)
			b, e := os.ReadFile(p)
			if e != nil {
				return nil, w, e
			}
			sum := sha256.Sum256(b)
			if hasPrev && sum == prev {
				continue
			}
			prev = sum
			hasPrev = true
			t := int64(j) * 15000
			if j < len(matches) {
				if seconds, e := strconv.ParseFloat(matches[j][1], 64); e == nil {
					t = int64(seconds * 1000)
				}
			}
			if t < 0 {
				t = 0
			}
			frames = append(frames, VisualFrame{TimeMS: s.StartMS + t, Source: s.Source, Image: filepath.ToSlash(filepath.Join(sub, name))})
		}
	}
	sort.SliceStable(frames, func(i, j int) bool { return frames[i].TimeMS < frames[j].TimeMS })
	for i := range frames {
		frames[i].Index = i
	}
	if len(frames) > 0 {
		w = append(w, "Screen-share screenshots are sampled on scene changes and periodically; brief visual events could be missed. Interpret images using a vision-capable agent.")
	}
	return frames, w, nil
}
