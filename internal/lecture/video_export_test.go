package lecture

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVideoPreview(t *testing.T) {
	ff, e := exec.LookPath("ffmpeg")
	if e != nil {
		t.Skip("optional FFmpeg integration")
	}
	root := t.TempDir()
	id := strings.Repeat("c", 24)
	dir, _ := Dir(root, id)
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for i, name := range []string{"one.png", "two.png"} {
		im := image.NewRGBA(image.Rect(0, 0, 160, 90))
		for y := 0; y < 90; y++ {
			for x := 0; x < 160; x++ {
				im.Set(x, y, color.RGBA{R: byte(100 * i), G: 100, B: byte(100 * (1 - i)), A: 255})
			}
		}
		f, e := os.Create(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(f, im); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
	pcm := make([]byte, 2*sampleRate*2)
	if e = os.WriteFile(filepath.Join(dir, "lecture.wav"), append(wavHeader(uint32(len(pcm))), pcm...), 0600); e != nil {
		t.Fatal(e)
	}
	m := Manifest{ID: id, DurationMS: 2000, Audio: "lecture.wav", Boards: []Board{{TimeMS: 0, Image: "one.png"}}, Visuals: []VisualFrame{{TimeMS: 1000, Image: "two.png"}}}
	if e = SaveManifest(dir, m); e != nil {
		t.Fatal(e)
	}
	result, e := ExportVideo(context.Background(), root, id, ff, "auto")
	if e != nil || result.Bytes == 0 || result.Kind != "sampled-evidence-preview" || !strings.Contains(result.Warning, "not the original") || !strings.Contains(result.Warning, "Original screen-motion export unavailable") {
		t.Fatalf("preview %+v %v", result, e)
	}
	if b, e := exec.Command(ff, "-nostdin", "-v", "error", "-i", result.Path, "-map", "0:v:0", "-map", "0:a:0", "-f", "null", "-").CombinedOutput(); e != nil {
		t.Fatalf("decode %v %s", e, b)
	}
}
func TestMissingVideoEvidence(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("d", 24)
	dir, _ := Dir(root, id)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := SaveManifest(dir, Manifest{ID: id, DurationMS: 2000}); e != nil {
		t.Fatal(e)
	}
	if _, e := ExportVideoPreview(context.Background(), root, id, ""); e == nil || !strings.Contains(e.Error(), "no visual evidence") {
		t.Fatalf("bad missing visual error %v", e)
	}
}
