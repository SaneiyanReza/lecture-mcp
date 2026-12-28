package lecture

import (
	"os"
	"path/filepath"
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
