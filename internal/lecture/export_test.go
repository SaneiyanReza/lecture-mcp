package lecture

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportAudio(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("a", 24)
	dir, _ := Dir(root, id)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	pcm := make([]byte, sampleRate*2)
	wav := append(wavHeader(uint32(len(pcm))), pcm...)
	if err := os.WriteFile(filepath.Join(dir, "lecture.wav"), wav, 0600); err != nil {
		t.Fatal(err)
	}
	if err := SaveManifest(dir, Manifest{ID: id, Audio: "lecture.wav"}); err != nil {
		t.Fatal(err)
	}
	out, err := ExportAudio(context.Background(), root, id, "wav", "missing")
	if err != nil || out.Bytes != int64(len(wav)) || out.Format != "wav" {
		t.Fatalf("bad WAV result %+v %v", out, err)
	}
	if _, err = ExportAudio(context.Background(), root, id, "../mp3", ""); err == nil {
		t.Fatal("accepted invalid format")
	}
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("optional FFmpeg integration")
	}
	out, err = ExportAudio(context.Background(), root, id, "mp3", ff)
	if err != nil || out.Bytes == 0 || out.Format != "mp3" {
		t.Fatalf("bad MP3 result %+v %v", out, err)
	}
	second, err := ExportAudio(context.Background(), root, id, "mp3", ff)
	if err != nil || second.Path != out.Path || second.Bytes != out.Bytes {
		t.Fatalf("cached result mismatch %+v %v", second, err)
	}
	if b, err := exec.Command(ff, "-v", "error", "-i", out.Path, "-f", "null", "-").CombinedOutput(); err != nil {
		t.Fatalf("decode error %v %s", err, b)
	}
}
func TestExportMissingOrUnsafeAudio(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("b", 24)
	dir, _ := Dir(root, id)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, audio := range []string{"", "../outside.wav", "missing.wav"} {
		if err := SaveManifest(dir, Manifest{ID: id, Audio: audio}); err != nil {
			t.Fatal(err)
		}
		if _, err := ExportAudio(context.Background(), root, id, "wav", ""); err == nil {
			t.Fatalf("accepted %q", audio)
		}
	}
}
