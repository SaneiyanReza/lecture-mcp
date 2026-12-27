package lecture

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDetectScreenStreams(t *testing.T) {
	raw := t.TempDir()
	main := filepath.Join(raw, "mainstream.xml")
	video := filepath.Join(raw, "screenshare_0_1.flv")
	data := `<root><Message time="4800"><String>streamAdded</String><Array><Object><streamType>screenShare</streamType><streamName>/screenshare_0_1</streamName><startTime>5000</startTime></Object><Object><streamType>cameraVoip</streamType><streamName>/cameraVoip_0_1</streamName></Object></Array></Message></root>`
	if e := os.WriteFile(main, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	streams, w := screenStreams([]string{main, video, filepath.Join(raw, "cameraVoip_0_1.flv")})
	if len(streams) != 1 || streams[0].StartMS != 5000 || streams[0].Source != "archive-screen-share" || len(w) != 0 {
		t.Fatalf("bad screen detection: %+v %v", streams, w)
	}
}
func TestDecodeScreenFrames(t *testing.T) {
	ff := os.Getenv("LECTURE_MCP_TEST_FFMPEG")
	if ff == "" {
		var e error
		ff, e = exec.LookPath("ffmpeg")
		if e != nil {
			t.Skip("optional FFmpeg integration test")
		}
	}
	raw := t.TempDir()
	dir := t.TempDir()
	p := filepath.Join(raw, "screenshare_0_1.flv")
	cmd := exec.Command(ff, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=320x240:d=2", "-f", "lavfi", "-i", "color=c=blue:s=320x240:d=2", "-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0", "-c:v", "flv", "-f", "flv", p)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("create fixture: %v %s", e, b)
	}
	main := filepath.Join(raw, "mainstream.xml")
	data := `<root><Message time="5000"><String>streamAdded</String><Array><Object><streamType>screenShare</streamType><streamName>/screenshare_0_1</streamName><startTime>5000</startTime></Object></Array></Message></root>`
	if e := os.WriteFile(main, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	frames, w, e := extractVisualFrames(context.Background(), dir, []string{main, p}, Options{FFmpeg: ff})
	if e != nil || len(frames) < 2 {
		t.Fatalf("decode: %+v %v %v", frames, w, e)
	}
	if frames[0].TimeMS != 5000 || frames[1].TimeMS < 6800 || frames[1].TimeMS > 7200 {
		t.Fatalf("unexpected timestamps: %+v", frames)
	}
	for _, frame := range frames {
		if info, e := os.Stat(filepath.Join(dir, filepath.FromSlash(frame.Image))); e != nil || info.Size() == 0 {
			t.Fatal("missing frame")
		}
	}
}
