package lecture

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipFixture(t *testing.T, entries map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.zip")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for name, s := range entries {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(s)); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestUnsafeZIP(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", "..\\escape", "C:\\escape"} {
		t.Run(name, func(t *testing.T) {
			p := zipFixture(t, map[string]string{name: "no"})
			if e := extractZIP(p, t.TempDir()); e == nil {
				t.Fatalf("accepted unsafe %s", name)
			}
		})
	}
}
func TestBoardExtraction(t *testing.T) {
	// Entirely synthetic fixture, no institutional data or credentials.
	const xml = `<root>
 <Message time="1000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><x>20</x><y>30</y><htmlText>&lt;P&gt;Synthetic example&lt;/P&gt;</htmlText></newValue></Object></Array></Message>
 <Message time="2000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>2</name><newValue><type>line</type><x>20</x><y>40</y><width>80</width><height>50</height><basePercentX>0</basePercentX><basePercentY>0</basePercentY><headPercentX>1</headPercentX><headPercentY>1</headPercentY></newValue></Object></Array></Message>
 </root>`
	p := zipFixture(t, map[string]string{"ftcontent1.xml": xml})
	root := t.TempDir()
	m, e := Prepare(context.Background(), root, Options{Input: p, SkipTranscript: true, Title: "Synthetic"})
	if e != nil {
		t.Fatal(e)
	}
	if len(m.Boards) != 1 {
		t.Fatalf("got %d boards", len(m.Boards))
	}
	if m.Boards[0].Text[0] != "Synthetic example" {
		t.Fatalf("unexpected text: %v", m.Boards[0].Text)
	}
	dir, _ := Dir(root, m.ID)
	b, e := os.ReadFile(filepath.Join(dir, m.Boards[0].Image))
	if e != nil || !bytes.HasPrefix(b, []byte{137, 80, 78, 71}) {
		t.Fatalf("bad png %v", e)
	}
	read, e := LoadManifest(dir)
	if e != nil || read.ID != m.ID {
		t.Fatalf("manifest mismatch %v", e)
	}
	if len(m.Warnings) == 0 {
		t.Fatal("missing warnings for unavailable audio")
	}
}
func TestStreams(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "mainstream.xml")
	s := `<root><Message time="1234"><String>streamAdded</String><Array><Object><startTime>1250</startTime><streamName>/cameraVoip_0_1</streamName></Object></Array></Message><Message time="5000"/></root>`
	if e := os.WriteFile(main, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
	a := filepath.Join(dir, "cameraVoip_0_1.flv")
	ss, dur := streams([]string{main, a})
	if len(ss) != 1 || ss[0].Start != 1250 || dur != 5000 {
		t.Fatalf("bad timeline: %v %d", ss, dur)
	}
}
func TestContent(t *testing.T) {
	m := Manifest{ID: strings.Repeat("a", 24), DurationMS: 20000, Transcript: []Segment{{1000, 2000, "a"}, {15000, 17000, "b"}}}
	c, e := Content(m, 0, 10000)
	if e != nil || len(c.Transcript) != 1 || c.NextMS == nil || *c.NextMS != 10000 {
		t.Fatalf("bad page: %+v %v", c, e)
	}
	c, e = Content(m, 10000, 10000)
	if e != nil || len(c.Transcript) != 1 || c.NextMS != nil {
		t.Fatalf("bad final page %+v", c)
	}
	if _, e = Content(m, -1, 100); e == nil {
		t.Fatal("accepted negative start")
	}
	if _, e = Dir(t.TempDir(), "../escape"); e == nil {
		t.Fatal("accepted unsafe id")
	}
}
func TestPCMOverlay(t *testing.T) {
	f, e := os.Create(filepath.Join(t.TempDir(), "test.wav"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, e = f.Write(wavHeader(4)); e != nil {
		t.Fatal(e)
	}
	pcm := []byte{0x30, 0x75, 0, 0}
	for i := 0; i < 2; i++ {
		if _, e = overlay(f, bytes.NewReader(pcm), 44, 100); e != nil {
			t.Fatal(e)
		}
	}
	b := make([]byte, 4)
	if _, e = f.ReadAt(b, 44); e != nil {
		t.Fatal(e)
	}
	if v := int16(binary.LittleEndian.Uint16(b)); v != 32767 {
		t.Fatalf("expected saturation, got %d", v)
	}
}
