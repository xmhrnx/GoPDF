package studio

import (
	"github.com/xmhrnx/giode/v2"

	"gopdf/internal/annot"
	"gopdf/internal/editor"
	"gopdf/internal/geom"
	"gopdf/internal/pdf"
)

// moveGesture is markup being dragged with the select tool.
type moveGesture struct {
	page   int
	start  geom.Point
	origin annot.Annotation
}

// cursor is the pointer shape over pages for the active tool.
func (s *Studio) cursor() giode.Cursor {
	switch {
	case s.tool == ToolSelect:
		return giode.CursorDefault
	case s.tool.Kind() == annot.Text:
		return giode.CursorText
	case s.tool.Kind() == annot.Signature:
		return giode.CursorPointer
	default:
		return giode.CursorCrosshair
	}
}

// clickPage handles a click (no drag) at p on page.
func (s *Studio) clickPage(page int, p geom.Point, clicks int) {
	if s.inline().changed() {
		s.applyInline(nil)
		return
	}
	s.cancelInline()
	s.textCache.selection = pdf.Selection{}
	s.view.current = page
	s.ui.viewer.blurFields()
	if !s.canEdit() {
		return
	}
	if s.tool == ToolSelect || s.tool.Kind() == annot.Text {
		if a, ok := s.doc.Annotation(s.hitTest(page, p)); ok && a.Kind == annot.Text && (clicks >= 2 || s.tool.Kind() == annot.Text) {
			s.tool = ToolSelect
			s.selectAnnotation(a.ID)
			s.view.inspector = true
			s.ui.inspector.editText()
			return
		}
		if s.selectPDFText(page, p, p) {
			return
		}
	}
	switch {
	case s.tool == ToolSelect:
		s.selectAnnotation(s.hitTest(page, p))
	case s.tool.Kind() == annot.Text:
		s.placeText(page, p)
	case s.tool.Kind() == annot.Signature:
		s.placeSignature(page, p)
	}
}

func (s *Studio) hitTest(page int, p geom.Point) int64 {
	list := s.doc.Annots()
	if i := annot.TopmostAt(list, page, p); i >= 0 {
		return list[i].ID
	}
	return 0
}

// placeText adds a text box at p and opens it for typing.
func (s *Studio) placeText(page int, p geom.Point) {
	a := annot.New(editor.NewID(), page, annot.Text, p, s.memory.style(annot.Text))
	s.doc.AddAnnotation(a)
	s.tool = ToolSelect
	s.selectAnnotation(a.ID)
	s.view.inspector = true
	s.ui.inspector.editText()
}

// placeSignature puts the active signature centered at p, sealed with
// its digital ID when it has one, or asks for a new signature first.
func (s *Studio) placeSignature(page int, p geom.Point) {
	sig, ok := s.signatures.active(s)
	if !ok {
		s.ui.signer.show(func() { s.placeSignature(page, p) })
		return
	}
	a := annot.NewSignature(editor.NewID(), page, p, sig.Strokes, sig.Fills, sig.Aspect, s.memory.style(annot.Signature))
	if _, known := s.ids.info(sig.DigitalID); known {
		a.Seal = &annot.Seal{ID: sig.DigitalID}
	}
	s.keepOnPage(&a)
	s.doc.AddAnnotation(a)
	s.tool = ToolSelect
	s.selectAnnotation(a.ID)
}
