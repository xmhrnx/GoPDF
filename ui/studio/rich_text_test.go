package studio

import (
	"slices"
	"testing"

	"github.com/xmhrnx/giode/v2/ui/richdoc"

	"gopdf/internal/annot"
	"gopdf/internal/editor"
	"gopdf/internal/geom"
	"gopdf/internal/pdf"
)

func TestRichEditingOneBox(t *testing.T) {
	a := annot.New(1, 0, annot.Text, geom.Point{}, annot.DefaultStyle)
	a.Text = "Café one word"
	s := &Studio{doc: editor.NewSession(&pdf.Document{}, "", "test"), selected: a.ID}
	s.doc.AddAnnotation(a)
	section := newTextSection(s)
	s.ui = &views{s: s, inspector: &inspector{text: section}}
	section.sync()
	f := section.field
	f.Select(richdoc.Selection{Anchor: richdoc.Pos{Offset: 5}, Head: richdoc.Pos{Offset: 8}})
	s.toggleFormat(0)
	check := func() annot.Annotation {
		b, _ := s.selectedAnnot()
		if len(s.doc.Annots()) != 1 || b.Text != a.Text || len(b.Spans) != 3 || b.Spans[0].Style.Bold || !b.Spans[1].Style.Bold || b.Spans[1].Text != "one" || b.Spans[2].Style.Bold {
			t.Fatalf("wanted only one bold word: %+v", b)
		}
		return b
	}
	before := check()
	s.toggleFormat(1)
	s.setColor(annot.Swatches[1])
	b := check()
	if !b.Spans[1].Style.Italic || b.Spans[1].Style.Color != annot.Swatches[1] || b.Spans[2].Style.Italic || b.Spans[0].Style.Color != a.Color {
		t.Fatal(b.Spans)
	}
	f.Undo()
	f.Undo()
	if !slices.Equal(check().Spans, before.Spans) {
		t.Fatal("undo lost original formatting")
	}
	f.Redo()
	if !check().Spans[1].Style.Italic {
		t.Fatal("redo failed")
	}
	f.Select(richdoc.Caret(f.Doc().End()))
	s.toggleFormat(0)
	f.InsertText(" now")
	s.toggleFormat(0)
	f.InsertText(" plain")
	b, _ = s.selectedAnnot()
	if b.Text != "Café one word now plain" || len(b.Spans) != 5 || !b.Spans[3].Style.Bold || b.Spans[4].Style.Bold {
		t.Fatalf("typing marks: %+v", b)
	}
}

func TestRichTextParagraphs(t *testing.T) {
	a := annot.New(1, 0, annot.Text, geom.Point{}, annot.DefaultStyle)
	a.Text = "First line\n\nSecond line\n"
	state := richdoc.NewState(richDocument(a))
	state.Select(richdoc.Selection{Anchor: richdoc.Pos{Offset: 6}, Head: richdoc.Pos{Block: 2, Offset: 6}})
	state.ToggleMark(richdoc.Underline)
	state.ToggleMark(richdoc.Strike)
	b := a.Clone()
	readRichText(&b, state.Doc)
	if b.Text != a.Text || richDocument(b).Text() != a.Text {
		t.Fatal(b.Text)
	}
	lines := b.TextLines()
	if len(lines) != 4 || len(lines[0]) != 2 || len(lines[2]) != 2 || !lines[0][1].Style.Strike || !lines[2][0].Style.Underline || lines[2][1].Style.Strike {
		t.Fatalf("line breaks lost formatting: %+v", lines)
	}
	clone := b.Clone()
	clone.Spans[0].Text = "Different"
	if b.Spans[0].Text == clone.Spans[0].Text {
		t.Fatal("cloned text shares mutable storage")
	}
}
