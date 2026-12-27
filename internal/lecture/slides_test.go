package lecture

import (
	"strings"
	"testing"
)

func TestOfficeText(t *testing.T) {
	p := zipFixture(t, map[string]string{
		"ppt/slides/slide2.xml": `<p:sld xmlns:p="p" xmlns:a="a"><a:t>Second</a:t></p:sld>`,
		"ppt/slides/slide1.xml": `<p:sld xmlns:p="p" xmlns:a="a"><a:t>First</a:t></p:sld>`,
	})
	s, e := officeText(p)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(s, "[Slide 1]") || strings.Index(s, "First") > strings.Index(s, "Second") {
		t.Fatalf("invalid slide order: %s", s)
	}
}
