package lecture

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const maxSlideText = 1 << 20

var slideName = regexp.MustCompile("^ppt/slides/slide([0-9]+)\\.xml$")

func textXML(r io.Reader) (string, error) {
	d := xml.NewDecoder(io.LimitReader(r, 16<<20))
	var b strings.Builder
	for {
		tok, e := d.Token()
		if e == io.EOF {
			return b.String(), nil
		}
		if e != nil {
			return "", e
		}
		if el, ok := tok.(xml.StartElement); ok && el.Name.Local == "t" {
			var txt string
			if e = d.DecodeElement(&txt, &el); e != nil {
				return "", e
			}
			if b.Len()+len(txt)+1 > maxSlideText {
				return "", fmt.Errorf("slide text exceeds limit")
			}
			b.WriteString(txt)
			b.WriteByte('\n')
		}
	}
}
func officeText(path string) (string, error) {
	z, e := zip.OpenReader(path)
	if e != nil {
		return "", e
	}
	defer z.Close()
	type entry struct {
		f     *zip.File
		index int
	}
	var entries []entry
	for _, f := range z.File {
		if f.Name == "word/document.xml" {
			entries = append(entries, entry{f, 0})
		}
		if m := slideName.FindStringSubmatch(f.Name); len(m) > 1 {
			n, _ := strconv.Atoi(m[1])
			entries = append(entries, entry{f, n})
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].index < entries[j].index })
	var b strings.Builder
	for _, v := range entries {
		if v.f.UncompressedSize64 > 16<<20 {
			return "", fmt.Errorf("Office XML part too large")
		}
		r, e := v.f.Open()
		if e != nil {
			return "", e
		}
		s, e := textXML(r)
		r.Close()
		if e != nil {
			return "", e
		}
		if b.Len()+len(s) > maxSlideText {
			return "", fmt.Errorf("asset text exceeds limit")
		}
		if v.index > 0 {
			fmt.Fprintf(&b, "\n[Slide %d]\n", v.index)
		}
		b.WriteString(s)
	}
	return b.String(), nil
}
func extractSlideText(ctx context.Context, dir, p string, index int) (string, error) {
	var text string
	var e error
	switch strings.ToLower(filepath.Ext(p)) {
	case ".pptx", ".docx":
		text, e = officeText(p)
	case ".pdf":
		exe, err := exec.LookPath("pdftotext")
		if err != nil {
			return "", fmt.Errorf("pdftotext unavailable")
		}
		cmd := exec.CommandContext(ctx, exe, "-layout", "-enc", "UTF-8", p, "-")
		var output bytes.Buffer
		cmd.Stdout = &limitedWriter{w: &output, remain: maxSlideText}
		cmd.Stderr = io.Discard
		e = cmd.Run()
		text = output.String()
	default:
		return "", fmt.Errorf("legacy asset type has no text extractor")
	}
	if e != nil {
		return "", e
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("no extractable text")
	}
	if e = os.MkdirAll(filepath.Join(dir, "slides"), 0700); e != nil {
		return "", e
	}
	name := filepath.ToSlash(filepath.Join("slides", fmt.Sprintf("asset-%d.txt", index)))
	if e = os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(text), 0600); e != nil {
		return "", e
	}
	return name, nil
}

type limitedWriter struct {
	w      io.Writer
	remain int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if len(p) > l.remain {
		return 0, fmt.Errorf("asset text exceeds limit")
	}
	n, e := l.w.Write(p)
	l.remain -= n
	return n, e
}

func discoverSlideReferences(files []string, embedded []Slide) []Slide {
	seen := map[string]bool{}
	for _, s := range embedded {
		seen["name:"+strings.ToLower(s.Name)] = true
	}
	var result []Slide
	for _, p := range files {
		if !strings.EqualFold(filepath.Base(p), "mainstream.xml") {
			continue
		}
		root, e := parseXML(p)
		if e != nil {
			continue
		}
		root.walk("Message", func(m *node) {
			m.walk("documentDescriptor", func(d *node) {
				name := strings.TrimSpace(d.field("theName"))
				kind := strings.ToLower(d.field("theType"))
				if name == "" || (kind != "pdf2swf" && !strings.Contains(kind, "producer") && !strings.HasSuffix(strings.ToLower(name), ".pdf") && !strings.HasSuffix(strings.ToLower(name), ".pptx")) {
					return
				}
				id := d.field("scoID")
				if id == "" {
					id = name
				}
				if seen["id:"+id] || seen["name:"+strings.ToLower(name)] {
					return
				}
				seen["id:"+id] = true
				result = append(result, Slide{Name: filepath.Base(name), Source: "reference-only", StartMS: m.millis()})
			})
		})
	}
	return result
}
