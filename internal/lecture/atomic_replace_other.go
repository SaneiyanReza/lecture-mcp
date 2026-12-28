//go:build !windows

package lecture

import "os"

func replacePrivateFile(source, target string) error {
	return os.Rename(source, target)
}
