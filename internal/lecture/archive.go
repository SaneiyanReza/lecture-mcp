package lecture

import (
	"archive/zip"
	"bufio"
	"bytes"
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
	u, e := archiveRequestURL(input)
	if e != nil {
		return "", e
	}
	return downloadArchive(ctx, u, dir, nil)
}

func archiveRequestURL(input string) (*url.URL, error) {
	u, e := url.Parse(input)
	if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, errors.New("use an authorized HTTPS Adobe Connect recording or a local ZIP")
	}
	// Keep the caller's authorized query parameters, never log or persist the URL.
	if !strings.HasSuffix(strings.ToLower(u.Path), ".zip") {
		u.Path = path.Join(u.Path, "output", path.Base(u.Path)+".zip")
		q := u.Query()
		q.Set("download", "zip")
		u.RawQuery = q.Encode()
	}
	u.Fragment = ""
	return u, nil
}

func downloadArchive(ctx context.Context, u *url.URL, dir string, transport http.RoundTripper) (string, error) {
	p := filepath.Join(dir, "source.zip")
	c := http.Client{Transport: transport, Timeout: 20 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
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
		return "", downloadStatusError(res.StatusCode)
	}
	writeStage(dir, "download", res.ContentLength)
	if res.ContentLength > maxArchiveBytes {
		return "", errors.New("archive exceeds 2 GiB limit")
	}
	reader := bufio.NewReader(res.Body)
	prefix, _ := reader.Peek(512)
	lower := bytes.ToLower(bytes.TrimSpace(prefix))
	if bytes.HasPrefix(lower, []byte("<!doctype html")) || bytes.HasPrefix(lower, []byte("<html")) || bytes.HasPrefix(lower, []byte("<head")) {
		body, _ := io.ReadAll(io.LimitReader(reader, 64<<10))
		return "", htmlDownloadError(body)
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	n, e := io.Copy(f, io.LimitReader(reader, maxArchiveBytes+1))
	closeErr := f.Close()
	if e != nil || closeErr != nil || n > maxArchiveBytes {
		_ = os.Remove(p)
		return "", errors.New("download incomplete or above limit")
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		_ = os.Remove(p)
		return "", errors.New("server did not return a valid ZIP archive; check the authorized recording session or provide a ZIP export")
	}
	z.Close()
	return p, nil
}
func downloadStatusError(status int) error {
	switch status {
	case 401, 403:
		return fmt.Errorf("recording download HTTP %d: access denied or session expired; get a fresh authorized link or ZIP", status)
	case 404:
		return fmt.Errorf("recording download HTTP %d: archive endpoint not found; provide the authorized ZIP", status)
	case 429:
		return fmt.Errorf("recording download HTTP %d: rate limited; wait before retrying", status)
	default:
		if status >= 500 && status <= 599 {
			return fmt.Errorf("recording server HTTP %d: temporarily unavailable; try again later or use an authorized ZIP", status)
		}
		return fmt.Errorf("recording download HTTP %d; provide an authorized ZIP if necessary", status)
	}
}
func htmlDownloadError(body []byte) error {
	text := strings.ToLower(string(body))
	if strings.Contains(text, "template") && (strings.Contains(text, "looking") || strings.Contains(text, "not working") || strings.Contains(text, "default template")) {
		return errors.New("Adobe Connect returned a template/playback error instead of a ZIP; obtain an authorized archive ZIP or local recording export")
	}
	if strings.Contains(text, "login") || strings.Contains(text, "sign in") || strings.Contains(text, "session expired") {
		return errors.New("server returned a login/session page instead of a ZIP; use a fresh authorized recording link or ZIP")
	}
	return errors.New("server returned HTML instead of a ZIP; the archive may not be available with this link")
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
