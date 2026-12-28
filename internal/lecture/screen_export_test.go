package lecture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestScreenMotionTimeline(t *testing.T) {
	ff, e := exec.LookPath("ffmpeg")
	if e != nil {
		t.Skip("optional FFmpeg integration")
	}
	probe, e := ffprobeFor(ff)
	if e != nil {
		t.Skip("optional ffprobe integration")
	}
	root := t.TempDir()
	id := strings.Repeat("a", 24)
	dir, _ := Dir(root, id)
	raw := filepath.Join(dir, "raw")
	if e = os.MkdirAll(raw, 0700); e != nil {
		t.Fatal(e)
	}
	first := filepath.Join(raw, "screenshare_0_1.flv")
	second := filepath.Join(raw, "screenshare_0_2.flv")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "color=c=red:s=160x90:d=1:r=15", "-f", "lavfi", "-i", "color=c=lime:s=160x90:d=1:r=15", "-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0", "-c:v", "flv", "-f", "flv", first},
		{"-f", "lavfi", "-i", "color=c=blue:s=160x90:d=1:r=15", "-c:v", "flv", "-f", "flv", second},
	} {
		if b, e := exec.Command(ff, append([]string{"-nostdin", "-v", "error"}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("fixture creation %v %s", e, b)
		}
	}
	xml := `<root><Message time="500"><String>streamAdded</String><Object><streamName>screenshare_0_1</streamName><streamType>screenShare</streamType><startTime>500</startTime></Object></Message><Message time="2000"><String>streamAdded</String><Object><streamName>screenshare_0_2</streamName><streamType>screenShare</streamType><startTime>2000</startTime></Object></Message><Message time="4000"/></root>`
	if e = os.WriteFile(filepath.Join(raw, "mainstream.xml"), []byte(xml), 0600); e != nil {
		t.Fatal(e)
	}
	pcm := make([]byte, 4*sampleRate*2)
	if e = os.WriteFile(filepath.Join(dir, "lecture.wav"), append(wavHeader(uint32(len(pcm))), pcm...), 0600); e != nil {
		t.Fatal(e)
	}
	if e = SaveManifest(dir, Manifest{ID: id, DurationMS: 4000, Audio: "lecture.wav"}); e != nil {
		t.Fatal(e)
	}
	streams, skipped, e := originalScreenStreams(context.Background(), dir, probe)
	if e != nil || skipped != 0 || len(streams) != 2 {
		t.Fatalf("streams %+v %d %v", streams, skipped, e)
	}
	out, e := ExportVideo(context.Background(), root, id, ff, "auto")
	if e != nil || out.Kind != "screen-motion-reconstruction" || out.Bytes == 0 {
		t.Fatalf("export %+v %v", out, e)
	}
	if b, e := exec.Command(ff, "-nostdin", "-v", "error", "-i", out.Path, "-map", "0:v:0", "-map", "0:a:0", "-f", "null", "-").CombinedOutput(); e != nil {
		t.Fatalf("decode %v %s", e, b)
	}
	for _, tc := range []struct {
		time  float64
		color int
	}{{0.2, -1}, {1.0, 0}, {1.75, 1}, {2.25, 2}, {3.5, -1}} {
		b, e := exec.Command(ff, "-nostdin", "-v", "error", "-ss", fmt.Sprintf("%.3f", tc.time), "-i", out.Path, "-frames:v", "1", "-vf", "scale=1:1", "-pix_fmt", "rgb24", "-f", "rawvideo", "pipe:1").Output()
		if e != nil || len(b) < 3 {
			t.Fatalf("sample %.2f %v", tc.time, e)
		}
		if tc.color < 0 {
			if b[0] > 25 || b[1] > 25 || b[2] > 25 {
				t.Fatalf("expected black at %.2f: %v", tc.time, b[:3])
			}
		} else {
			for i := 0; i < 3; i++ {
				if i == tc.color && b[i] < 130 {
					t.Fatalf("expected color %d at %.2f: %v", tc.color, tc.time, b[:3])
				}
				if i != tc.color && b[i] > 70 {
					t.Fatalf("unexpected channel at %.2f: %v", tc.time, b[:3])
				}
			}
		}
	}
}
func TestUncertainScreenTimeline(t *testing.T) {
	dir := t.TempDir()
	raw := filepath.Join(dir, "raw")
	if e := os.Mkdir(raw, 0700); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"screenshare_a.flv", "screenshare_b.flv"} {
		if e := os.WriteFile(filepath.Join(raw, p), []byte("synthetic"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if _, _, e := originalScreenStreams(context.Background(), dir, "unused"); !errors.Is(e, ErrUncertainScreenTiming) {
		t.Fatalf("expected uncertain timing, got %v", e)
	}
}
func TestNoOriginalScreen(t *testing.T) {
	if _, _, e := originalScreenStreams(context.Background(), t.TempDir(), "unused"); !errors.Is(e, ErrNoScreenMedia) {
		t.Fatalf("expected missing screen, got %v", e)
	}
}
