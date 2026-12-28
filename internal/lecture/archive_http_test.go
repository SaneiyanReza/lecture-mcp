package lecture

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthorizedArchiveURL(t *testing.T) {
	u, err := archiveRequestURL("https://example.invalid/recording/?session=synthetic&proto=true#ignored")
	if err != nil || u.Path != "/recording/output/recording.zip" || u.Query().Get("session") != "synthetic" || u.Query().Get("download") != "zip" || u.Fragment != "" {
		t.Fatalf("bad archive url %v %v", u, err)
	}
	for _, s := range []string{"http://example.invalid/abc", "https://user:pass@example.invalid/abc"} {
		if _, err := archiveRequestURL(s); err == nil {
			t.Fatal("accepted unsafe source")
		}
	}
}
func TestArchiveHTTPScenarios(t *testing.T) {
	var bb bytes.Buffer
	zw := zip.NewWriter(&bb)
	w, _ := zw.Create("synthetic.txt")
	_, _ = w.Write([]byte("example"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name              string
		status            int
		body              []byte
		contentType, want string
	}{
		{"valid archive", 200, bb.Bytes(), "application/zip", ""},
		{"mislabelled zip", 200, bb.Bytes(), "text/html", ""},
		{"expired session", 403, []byte("denied"), "text/plain", "access denied"},
		{"template error", 200, []byte("<!doctype html><html>The template you are looking at is not working</html>"), "text/html", "template/playback"},
		{"login page", 200, []byte("<html>Please login</html>"), "text/html", "login/session"},
		{"temporary upstream issue", 503, []byte("traffic"), "text/plain", "temporarily unavailable"},
		{"rate limiter", 429, []byte("retry later"), "text/plain", "rate limited"},
		{"invalid binary", 200, []byte("not zip"), "application/octet-stream", "valid ZIP"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/abc/output/abc.zip" {
					t.Errorf("unexpected endpoint: %s", r.URL.Path)
				}
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				_, _ = w.Write(tc.body)
			}))
			defer srv.Close()
			u, err := archiveRequestURL(srv.URL + "/abc/?session=SYNTHETIC_SECRET")
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			out, err := downloadArchive(context.Background(), u, dir, srv.Client().Transport)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				got, e := os.ReadFile(out)
				if e != nil || !bytes.Equal(got, bb.Bytes()) {
					t.Fatalf("archive mismatch %v", e)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "SYNTHETIC_SECRET") {
					t.Fatalf("bad failure: %v", err)
				}
				if _, e := os.Stat(filepath.Join(dir, "source.zip")); !os.IsNotExist(e) {
					t.Fatalf("failed download left archive: %v", e)
				}
			}
		})
	}
}
func TestArchiveRejectsCrossHostRedirect(t *testing.T) {
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("cross host redirect followed") }))
	defer other.Close()
	src := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, http.StatusFound) }))
	defer src.Close()
	u, _ := archiveRequestURL(src.URL + "/abc?session=SYNTHETIC_SECRET")
	if _, err := downloadArchive(context.Background(), u, t.TempDir(), src.Client().Transport); err == nil || strings.Contains(err.Error(), "SYNTHETIC_SECRET") {
		t.Fatalf("unexpected redirect result %v", err)
	}
}
