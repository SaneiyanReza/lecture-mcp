package lecture

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type node struct {
	Name     string
	Attr     map[string]string
	Text     string
	Children []*node
}

func parseXML(path string) (*node, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if info.Size() > 64<<20 {
		return nil, fmt.Errorf("XML stream exceeds 64 MiB")
	}
	d := xml.NewDecoder(f)
	root := &node{Name: "root"}
	stack := []*node{root}
	for {
		token, e := d.Token()
		if e == io.EOF {
			return root, nil
		}
		if e != nil {
			return nil, e
		}
		switch v := token.(type) {
		case xml.StartElement:
			if len(stack) > 128 {
				return nil, fmt.Errorf("XML nesting too deep")
			}
			n := &node{Name: v.Name.Local, Attr: map[string]string{}}
			for _, a := range v.Attr {
				n.Attr[a.Name.Local] = a.Value
			}
			p := stack[len(stack)-1]
			p.Children = append(p.Children, n)
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			p := stack[len(stack)-1]
			p.Text += string(v)
		}
	}
}
func (n *node) child(name string) *node {
	if n != nil {
		for _, c := range n.Children {
			if strings.EqualFold(c.Name, name) {
				return c
			}
			if strings.EqualFold(c.Attr["name"], name) {
				return c
			}
		}
	}
	return nil
}
func (n *node) value() string {
	if n == nil {
		return ""
	}
	if s := strings.TrimSpace(n.Text); s != "" {
		return s
	}
	for _, k := range []string{"value", "val"} {
		if s := n.Attr[k]; s != "" {
			return s
		}
	}
	for _, c := range n.Children {
		if s := c.value(); s != "" {
			return s
		}
	}
	return ""
}
func (n *node) field(name string) string { return n.child(name).value() }
func (n *node) num(name string, def float64) float64 {
	v, e := strconv.ParseFloat(n.field(name), 64)
	if e != nil {
		return def
	}
	return v
}
func (n *node) walk(name string, fn func(*node)) {
	if n == nil {
		return
	}
	if strings.EqualFold(n.Name, name) {
		fn(n)
	}
	for _, c := range n.Children {
		c.walk(name, fn)
	}
}
func (n *node) millis() int64 { v, _ := strconv.ParseFloat(n.Attr["time"], 64); return int64(v) }
