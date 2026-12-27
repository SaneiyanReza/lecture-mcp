package lecture

import (
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var pageRE = regexp.MustCompile("set_WB_So_([0-9]+)")
var tagRE = regexp.MustCompile("<[^>]+>")
var breaksRE = regexp.MustCompile("(?i)<(?:br|/p|/div)[^>]*>")

func plainText(s string) string {
	return strings.TrimSpace(html.UnescapeString(tagRE.ReplaceAllString(breaksRE.ReplaceAllString(s, "\n"), "")))
}
func unwrap(n *node) *node {
	if n != nil && len(n.Children) == 1 && strings.EqualFold(n.Children[0].Name, "Object") {
		return n.Children[0]
	}
	return n
}
func pageOf(n *node) string {
	if n == nil {
		return ""
	}
	if m := pageRE.FindStringSubmatch(n.Text); len(m) > 1 {
		return m[1]
	}
	for _, v := range n.Attr {
		if m := pageRE.FindStringSubmatch(v); len(m) > 1 {
			return m[1]
		}
	}
	for _, c := range n.Children {
		if p := pageOf(c); p != "" {
			return p
		}
	}
	return ""
}

type boardState struct {
	Shapes   map[string]*node
	Last     int64
	LastSave int64
	Dirty    bool
}

func parseBoards(paths []string, dir string) ([]Board, []string, error) {
	var result []Board
	var warnings []string
	if e := os.MkdirAll(filepath.Join(dir, "whiteboard"), 0700); e != nil {
		return nil, nil, e
	}
	states := map[string]*boardState{}
	capture := func(p string, s *boardState) error {
		if !s.Dirty || len(s.Shapes) == 0 {
			return nil
		}
		b, e := renderBoard(dir, p, s.Last, s.Shapes, len(result))
		if e != nil {
			return e
		}
		result = append(result, b)
		s.Dirty = false
		s.LastSave = s.Last
		return nil
	}
	for _, path := range paths {
		if !strings.HasPrefix(strings.ToLower(filepath.Base(path)), "ftcontent") || !strings.HasSuffix(strings.ToLower(path), ".xml") {
			continue
		}
		root, e := parseXML(path)
		if e != nil {
			warnings = append(warnings, "Could not parse a whiteboard XML stream")
			continue
		}
		var messages []*node
		root.walk("Message", func(n *node) { messages = append(messages, n) })
		sort.SliceStable(messages, func(i, j int) bool { return messages[i].millis() < messages[j].millis() })
		for _, m := range messages {
			p := pageOf(m)
			if p == "" {
				continue
			}
			p = filepath.Base(path) + "-page-" + p
			s := states[p]
			if s == nil {
				s = &boardState{Shapes: map[string]*node{}}
				states[p] = s
			}
			t := m.millis()
			if s.Dirty && t-s.LastSave >= 15000 {
				if e = capture(p, s); e != nil {
					return nil, nil, e
				}
			}
			m.walk("Object", func(o *node) {
				code := strings.ToLower(o.field("code"))
				key := o.field("name")
				v := unwrap(o.child("newValue"))
				if key == "" {
					key = o.Attr["name"]
				}
				if v != nil && v.field("type") != "" {
					if key == "" {
						key = fmt.Sprintf("shape-%d-%d", t, len(s.Shapes))
					}
					s.Shapes[key] = v
					s.Dirty = true
				} else if (code == "delete" || code == "remove") && key != "" {
					delete(s.Shapes, key)
					s.Dirty = true
				}
			})
			if s.Dirty {
				s.Last = t
			}
		}
	}
	for p, s := range states {
		if e := capture(p, s); e != nil {
			return nil, nil, e
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].TimeMS < result[j].TimeMS })
	for i := range result {
		result[i].Index = i
	}
	if len(result) == 0 {
		warnings = append(warnings, "No recognized Adobe whiteboard events found; whiteboard is not verified.")
	}
	return result, warnings, nil
}

type xy struct{ X, Y float64 }

func rgb(v float64) color.RGBA {
	i := uint32(v)
	return color.RGBA{uint8(i >> 16), uint8(i >> 8), uint8(i), 255}
}
func coord(v float64, dim int) float64 { return v }
func safeNumber(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Max(-4000, math.Min(4000, v))
}
func renderBoard(dir, p string, t int64, shapes map[string]*node, index int) (Board, error) {
	const width, height = 800, 600
	im := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range im.Pix {
		im.Pix[i] = 255
	}
	var svg strings.Builder
	svg.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"800\" height=\"600\" viewBox=\"0 0 800 600\"><rect width=\"800\" height=\"600\" fill=\"white\"/>")
	b := Board{Page: p, TimeMS: t}
	keys := make([]string, 0, len(shapes))
	for k := range shapes {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := shapes[keys[i]].num("depth", shapes[keys[i]].num("z", 0)), shapes[keys[j]].num("depth", shapes[keys[j]].num("z", 0))
		if a == b {
			return keys[i] < keys[j]
		}
		return a < b
	})
	for _, k := range keys {
		s := shapes[k]
		typ := strings.ToLower(s.field("type"))
		x := safeNumber(coord(s.num("x", 0), width))
		y := safeNumber(coord(s.num("y", 0), height))
		w := safeNumber(coord(s.num("width", 0), width))
		h := safeNumber(coord(s.num("height", 0), height))
		col := rgb(s.num("strokeColor", s.num("strokeCol", 0)))
		sw := safeNumber(s.num("strokeWidth", s.num("strokeWeight", s.num("thickness", 2))))
		if sw < 1 {
			sw = 1
		}
		if sw > 16 {
			sw = 16
		}
		css := fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
		line := func(a, c xy) {
			drawLine(im, a, c, col, int(sw))
			fmt.Fprintf(&svg, "<line x1=\"%g\" y1=\"%g\" x2=\"%g\" y2=\"%g\" stroke=\"%s\" stroke-width=\"%g\" stroke-linecap=\"round\"/>", a.X, a.Y, c.X, c.Y, css, sw)
		}
		switch typ {
		case "text":
			text := plainText(s.field("htmlText"))
			if text == "" {
				text = plainText(s.field("text"))
			}
			if text != "" {
				b.Text = append(b.Text, text)
				for i, l := range strings.Split(text, "\n") {
					fmt.Fprintf(&svg, "<text x=\"%g\" y=\"%g\" font-size=\"16\" font-family=\"sans-serif\">%s</text>", x, y+18+float64(i*19), html.EscapeString(l))
				}
			}
		case "pencil", "pen", "freehand":
			pts := s.child("pts")
			var coords []xy
			pts.walk("Object", func(n *node) {
				if n.field("x") != "" && n.field("y") != "" {
					coords = append(coords, xy{safeNumber(x + n.num("x", 0)*w), safeNumber(y + n.num("y", 0)*h)})
				}
			})
			for i := 1; i < len(coords); i++ {
				line(coords[i-1], coords[i])
			}
		case "line", "arrow":
			line(xy{safeNumber(x + w*s.num("basePercentX", 0)), safeNumber(y + h*s.num("basePercentY", 0))}, xy{safeNumber(x + w*s.num("headPercentX", 1)), safeNumber(y + h*s.num("headPercentY", 1))})
		case "rectangle", "rect":
			line(xy{x, y}, xy{x + w, y})
			line(xy{x + w, y}, xy{x + w, y + h})
			line(xy{x + w, y + h}, xy{x, y + h})
			line(xy{x, y + h}, xy{x, y})
		}
	}
	svg.WriteString("</svg>")
	base := "board-" + strconv.Itoa(index)
	if e := os.WriteFile(filepath.Join(dir, "whiteboard", base+".svg"), []byte(svg.String()), 0600); e != nil {
		return b, e
	}
	f, e := os.Create(filepath.Join(dir, "whiteboard", base+".png"))
	if e != nil {
		return b, e
	}
	e = png.Encode(f, im)
	ce := f.Close()
	if e != nil {
		return b, e
	}
	if ce != nil {
		return b, ce
	}
	b.Image = filepath.ToSlash(filepath.Join("whiteboard", base+".png"))
	return b, nil
}
func drawLine(im *image.RGBA, a, b xy, col color.RGBA, stroke int) {
	dx, dy := b.X-a.X, b.Y-a.Y
	steps := int(math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))))
	if steps < 1 {
		steps = 1
	}
	if steps > 10000 {
		steps = 10000
	}
	for i := 0; i <= steps; i++ {
		x := int(a.X + dx*float64(i)/float64(steps))
		y := int(a.Y + dy*float64(i)/float64(steps))
		for j := -stroke / 2; j <= stroke/2; j++ {
			for k := -stroke / 2; k <= stroke/2; k++ {
				im.SetRGBA(x+j, y+k, col)
			}
		}
	}
}
