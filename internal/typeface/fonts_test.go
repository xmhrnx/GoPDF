package typeface

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font/gofont/gobolditalic"
)

func TestFontImport(t *testing.T) {
	face, err := Read(bytes.NewReader(gobolditalic.TTF))
	if err != nil {
		t.Fatal(err)
	}
	if !face.Bold || !face.Italic || face.Family != "Go" {
		t.Fatalf("unexpected metadata %+v", face.Format)
	}
	dir := filepath.Join(t.TempDir(), "fonts")
	for range 2 {
		if err := face.Save(dir); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("font entries %v, %v", entries, err)
	}
	b, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil || !bytes.Equal(face.Data, b) {
		t.Fatal("stored font changed")
	}
	if _, err = Read(bytes.NewBufferString("malformed.ttf")); err == nil {
		t.Fatal("accepted invalid font")
	}
}

func TestFontMatch(t *testing.T) {
	for _, name := range []string{"ABCDEF+Times-BoldItalic", "Helvetica-BoldOblique", "Courier-BoldOblique", "GoMono-BoldItalic"} {
		k, ok := Match(name)
		if !ok || !k.Bold || !k.Italic {
			t.Errorf("%s: %+v", name, k)
		}
	}
	if _, ok := Match("ABCDEF+Uninstalled"); ok {
		t.Error("silently substituted a font")
	}
}
