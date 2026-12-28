package lecture

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestAtomicReplacementWaitsForTransientWindowsReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := writePrivateAtomic(path, []byte("old")); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	go func() {
		time.Sleep(40 * time.Millisecond)
		closed <- reader.Close()
	}()
	err = writePrivateAtomic(path, []byte("new"))
	if closeErr := <-closed; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new" {
		t.Fatalf("replacement incomplete: %q, %v", got, err)
	}
}

func TestAtomicReaderWaitsForTransientWindowsSharingViolation(t *testing.T) {
	dir := t.TempDir()
	m := Manifest{ID: "manifest", Title: "verified"}
	if err := SaveManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	path, err := syscall.UTF16PtrFromString(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Exclusive handle deliberately prevents readers from opening this file.
	h, err := syscall.CreateFile(path, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	go func() {
		time.Sleep(40 * time.Millisecond)
		closed <- syscall.CloseHandle(h)
	}()
	got, err := LoadManifest(dir)
	if closeErr := <-closed; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || got.ID != m.ID || got.Title != m.Title {
		t.Fatalf("reader lost evidence: %q, %v", got.Title, err)
	}
}
