package lecture

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAtomicManifestReaders(t *testing.T) {
	dir := t.TempDir()
	m := Manifest{ID: strings.Repeat("a", 24), Title: "initial"}
	if e := SaveManifest(dir, m); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 30; j++ {
				r, e := LoadManifest(dir)
				if e != nil || r.ID != m.ID {
					t.Errorf("reader saw incomplete manifest: %v", e)
					return
				}
			}
		}()
	}
	for j := 0; j < 30; j++ {
		next := m
		next.Title = strings.Repeat("x", 1024*(j+1))
		if e := SaveManifest(dir, next); e != nil {
			t.Fatal(e)
		}
	}
	wg.Wait()
}
func TestTranscriptionLockPreventsFocusRelabel(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("b", 24)
	dir, _ := Dir(root, id)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	original := Manifest{ID: id, Audio: "lecture.wav", TranscriptFocus: "hosts"}
	if e := SaveManifest(dir, original); e != nil {
		t.Fatal(e)
	}
	partial := filepath.Join(dir, "transcript.partial.json")
	if e := os.WriteFile(partial, []byte("[]"), 0600); e != nil {
		t.Fatal(e)
	}
	unlock, e := acquireTranscriptionLock(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer unlock()
	if _, e = TranscribeExisting(context.Background(), root, id, Options{AudioFocus: "all"}); e == nil || !strings.Contains(e.Error(), "locked") {
		t.Fatalf("unexpected result %v", e)
	}
	m, e := LoadManifest(dir)
	if e != nil || m.TranscriptFocus != "hosts" {
		t.Fatalf("focus changed %v %v", m.TranscriptFocus, e)
	}
	if _, e = os.Stat(partial); e != nil {
		t.Fatal("running attempt partial was removed")
	}
}
func TestFailedReplacementPreservesPriorTranscript(t *testing.T) {
	root := t.TempDir()
	id := strings.Repeat("c", 24)
	dir, _ := Dir(root, id)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	old := Manifest{ID: id, Audio: "lecture.wav", DurationMS: 5000, TranscriptFocus: "all", Transcript: []Segment{{StartMS: 0, EndMS: 1000, Text: "old evidence"}}}
	if e := SaveManifest(dir, old); e != nil {
		t.Fatal(e)
	}
	if _, e := TranscribeExisting(context.Background(), root, id, Options{Transcriber: filepath.Join(dir, "nonexistent-runner")}); e == nil {
		t.Fatal("expected missing runner failure")
	}
	current, e := LoadManifest(dir)
	if e != nil || len(current.Transcript) != 1 || current.Transcript[0].Text != "old evidence" {
		t.Fatalf("prior transcript lost: %+v %v", current, e)
	}
	stage, e := ReadStage(dir)
	if e != nil || stage.Stage != "transcription_failed" {
		t.Fatalf("incorrect stage: %+v %v", stage, e)
	}
	if _, e = os.Stat(filepath.Join(dir, ".transcribing")); !os.IsNotExist(e) {
		t.Fatal("lock remained after failure")
	}
}
func TestRunnerWithNoOutputDoesNotReuseStaleTranscript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX no-op executable fixture")
	}
	runner, e := exec.LookPath("true")
	if e != nil {
		t.Skip("no-op executable unavailable")
	}
	root := t.TempDir()
	id := strings.Repeat("d", 24)
	dir, _ := Dir(root, id)
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	old := Manifest{ID: id, Audio: "lecture.wav", DurationMS: 5000, TranscriptFocus: "all", Transcript: []Segment{{StartMS: 0, EndMS: 1000, Text: "old evidence"}}}
	if e = SaveManifest(dir, old); e != nil {
		t.Fatal(e)
	}
	raw := filepath.Join(dir, "transcript.json")
	if e = os.WriteFile(raw, []byte(`[{"start_ms":0,"end_ms":1000,"text":"old evidence"}]`), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = TranscribeExisting(context.Background(), root, id, Options{Transcriber: runner}); e == nil {
		t.Fatal("stale transcript incorrectly accepted as new result")
	}
	current, e := LoadManifest(dir)
	if e != nil || len(current.Transcript) != 1 || current.Transcript[0].Text != "old evidence" {
		t.Fatalf("prior transcript lost: %+v %v", current, e)
	}
	b, e := os.ReadFile(raw)
	if e != nil || !strings.Contains(string(b), "old evidence") {
		t.Fatal("prior raw result lost")
	}
}

func TestKernelLockRecoversAfterProcessKilled(t *testing.T) {
	dir := t.TempDir()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	child := exec.Command(exe, "--hold-lock", dir)
	if e = child.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	until := time.Now().Add(5 * time.Second)
	for {
		if _, e = os.Stat(filepath.Join(dir, "lock-ready")); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("child did not acquire lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if release, e := acquireTranscriptionLock(dir); e == nil {
		release()
		t.Fatal("second process acquired held lock")
	}
	if e = child.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	_ = child.Wait()
	release, e := acquireTranscriptionLock(dir)
	if e != nil {
		t.Fatal("kernel lock did not release after process kill", e)
	}
	defer release()
}
