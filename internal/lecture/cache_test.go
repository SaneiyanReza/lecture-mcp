package lecture

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordingFingerprintOmitsSession(t *testing.T) {
	a, e := SourceFingerprint("https://example.test/recording/?session=secret1&proto=true")
	if e != nil {
		t.Fatal(e)
	}
	b, e := SourceFingerprint("https://EXAMPLE.test/recording/output/recording.zip?download=zip&session=secret2")
	if e != nil || a != b {
		t.Fatal("same recording has different fingerprint")
	}
	c, e := SourceFingerprint("https://another.test/recording/?session=secret1")
	if e != nil || a == c {
		t.Fatal("different hosts collided")
	}
}
func TestCacheReuseAndRefresh(t *testing.T) {
	p := zipFixture(t, map[string]string{"ftcontent1.xml": `<root><Message time="1000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><htmlText>Example</htmlText></newValue></Object></Array></Message></root>`})
	root := t.TempDir()
	a, e := Prepare(context.Background(), root, Options{Input: p, SkipTranscript: true})
	if e != nil {
		t.Fatal(e)
	}
	b, e := Prepare(context.Background(), root, Options{Input: p, SkipTranscript: true})
	if e != nil || a.ID != b.ID {
		t.Fatalf("reuse failed: %v", e)
	}
	c, e := Prepare(context.Background(), root, Options{Input: p, SkipTranscript: true, ForceRefresh: true})
	if e != nil || a.ID == c.ID {
		t.Fatalf("refresh failed: %v", e)
	}
}
func TestPartialEvidence(t *testing.T) {
	dir := t.TempDir()
	m := Manifest{ID: strings.Repeat("a", 24), DurationMS: 10000}
	if e := SaveManifest(dir, m); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "transcript.partial.json"), []byte(`[{"start_ms":1,"end_ms":2000,"text":"evidence"}]`), 0600); e != nil {
		t.Fatal(e)
	}
	read, e := LoadEvidenceManifest(dir)
	if e != nil || read.TranscriptState != "partial" || len(read.Transcript) != 1 {
		t.Fatal("partial evidence not visible")
	}
	chunk, e := Content(read, 0, 5000)
	if e != nil || chunk.TranscriptState != "partial" || chunk.TranscriptAvailableUntilMS != 2000 {
		t.Fatal("partial evidence scope missing")
	}
}
