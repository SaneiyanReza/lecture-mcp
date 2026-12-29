package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMultilingualCatalogAndSourceHashes(t *testing.T) {
	c, e := loadMultilingualCatalog()
	if e != nil {
		t.Fatal(e)
	}
	if len(c.Packs) != 37 {
		t.Fatalf("pack count %d", len(c.Packs))
	}
	for _, lang := range []string{"fa-IR", "en-US", "ar-EG", "zh-Hant", "nn", "bn", "ckb"} {
		if _, _, e := resolveMultilingualPack(c, lang); e != nil {
			t.Fatal(e)
		}
	}
	if _, _, e = resolveMultilingualPack(c, "../../bad"); e == nil {
		t.Fatal("unexpected language")
	}
	base := filepath.Join("..", "..", multilingualSource)
	for _, a := range multilingualRuntimeAssets(c)[:3] {
		b, e := os.ReadFile(filepath.Join(base, a.Name))
		if e != nil {
			t.Fatal(e)
		}
		if int64(len(b)) != a.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != a.SHA256 {
			t.Fatalf("unmatched pinned artifact %s", a.Name)
		}
		if a.Name == "catalog.json" && !bytes.Equal(b, multilingualCatalogBytes) {
			t.Fatal("embedded catalog differs from source")
		}
	}
}
