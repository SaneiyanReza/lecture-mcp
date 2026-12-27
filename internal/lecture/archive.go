package lecture

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const maxArchiveBytes int64 = 2 << 30
const maxExpandedBytes uint64 = 8 << 30

func sourceArchive(ctx context.Context, input, dir string) (string, error) {
	if !strings.HasPrefix(input, "https://") && !strings.HasPrefix(input, "http://") {
		return filepath.Abs(input)
	}
	u, e := url.Parse(input)
	if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", errors.New("use an authorized HTTPS Adobe Connect recording or a local ZIP")
	}
	// Keep the caller's authorized query parameters, never log or persist the URL.
	if !strings.HasSuffix(strings.ToLower(u.Path), ".zip") {
		u.Path = path.Join(u.Path, "output", path.Base(u.Path)+".zip")
		q := u.Query()
		q.Set("download", "zip")
		u.RawQuery = q.Encode()
	}
	p := filepath.Join(dir, "source.zip")
	c := http.Client{Timeout: 20 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 4 || req.URL.Scheme != "https" || !strings.EqualFold(req.URL.Host, u.Host) {
			return errors.New("redirect outside the authorized recording host")
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return "", errors.New("invalid request")
	}
	res, e := c.Do(req)
	if e != nil {
		return "", errors.New("could not download recording; check access, network and session or provide ZIP")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("recording download HTTP %d; provide an authorized ZIP if necessary", res.StatusCode)
	}
	writeStage(dir, "download", res.ContentLength)
	if res.ContentLength > maxArchiveBytes {
		return "", errors.New("archive exceeds 2 GiB limit")
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	n, e := io.Copy(f, io.LimitReader(res.Body, maxArchiveBytes+1))
	closeErr := f.Close()
	if e != nil || closeErr != nil || n > maxArchiveBytes {
		_ = os.Remove(p)
		return "", errors.New("download incomplete or above limit")
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		_ = os.Remove(p)
		return "", errors.New("server did not return a ZIP; session may be expired")
	}
	z.Close()
	return p, nil
}
func extractZIP(src, dir string) error {
	z, e := zip.OpenReader(src)
	if e != nil {
		return e
	}
	defer z.Close()
	if len(z.File) > 20000 {
		return errors.New("too many archive entries")
	}
	var total uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > maxExpandedBytes-total {
			return errors.New("expanded archive too large")
		}
		total += f.UncompressedSize64
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if !filepath.IsLocal(filepath.FromSlash(name)) || strings.Contains(name, ":") || strings.ContainsRune(name, 0) || f.Mode()&os.ModeSymlink != 0 {
			return errors.New("unsafe archive entry")
		}
		clean := path.Clean(name)
		target := filepath.Join(dir, filepath.FromSlash(clean))
		if f.FileInfo().IsDir() {
			if e = os.MkdirAll(target, 0700); e != nil {
				return e
			}
			continue
		}
		if !f.Mode().IsRegular() {
			return errors.New("unsupported archive entry type")
		}
		if e = os.MkdirAll(filepath.Dir(target), 0700); e != nil {
			return e
		}
		if e = copyEntry(f, target); e != nil {
			return e
		}
	}
	return nil
}
func copyEntry(f *zip.File, target string) error {
	r, e := f.Open()
	if e != nil {
		return e
	}
	defer r.Close()
	w, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	n, e := io.Copy(w, io.LimitReader(r, int64(f.UncompressedSize64)+1))
	ce := w.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if uint64(n) != f.UncompressedSize64 {
		return errors.New("unexpected archive entry length")
	}
	return nil
}
func filesUnder(dir string) ([]string, error) {
	var out []string
	e := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			out = append(out, p)
		}
		return nil
	})
	return out, e
}
