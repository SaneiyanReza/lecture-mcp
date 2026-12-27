package lecture

import (
	"os"
	"path/filepath"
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

func TestDocumentReferences(t *testing.T) {
	p := filepath.Join(t.TempDir(), "mainstream.xml")
	data := `<root><Message time="1234"><Array><Object><newValue><documentDescriptor><theName>synthetic.pdf</theName><theType>pdf2swf</theType><scoID>fake</scoID></documentDescriptor></newValue></Object></Array></Message></root>`
	if e := os.WriteFile(p, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	refs := discoverSlideReferences([]string{p}, nil)
	if len(refs) != 1 || refs[0].Name != "synthetic.pdf" || refs[0].Source != "reference-only" || refs[0].StartMS != 1234 || refs[0].Path != "" {
		t.Fatalf("invalid reference: %+v", refs)
	}
	if got := discoverSlideReferences([]string{p}, []Slide{{Name: "synthetic.pdf"}}); len(got) != 0 {
		t.Fatal("duplicate embedded asset")
	}
}
