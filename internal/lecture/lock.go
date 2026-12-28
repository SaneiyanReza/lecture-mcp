package lecture

import (
	"fmt"
	"os"
	"path/filepath"
)

// A persistent lock inode plus an OS-owned exclusive lock avoids a stale marker
// after a killed process. Never unlink the pathname when releasing the lock:
// a waiter could otherwise acquire a different inode concurrently.
func lockArtifact(dir, name string) (func(), error) {
	path := filepath.Join(dir, name)
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("invalid lock file")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = tryFileLock(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() { _ = f.Close() }, nil
}
