package studio

import (
	"gopdf/internal/annot"
	"gopdf/internal/editor"
	"gopdf/internal/geom"
	"gopdf/internal/pdf"
)

// startGesture begins drawing or moving at p on page.
func (s *Studio) startGesture(page int, p geom.Point) {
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
	switch {
	case s.tool == ToolSelect:
		id := s.hitTest(page, p)
		if id == 0 {
			s.beginTextDrag(page, p)
			s.selectAnnotation(0)
			return
		}
		a, _ := s.doc.Annotation(id)
		s.selectAnnotation(id)
		s.doc.BeginChange()
		s.moving = &moveGesture{page: page, start: p, origin: a.Clone()}
	case s.tool.Kind() == annot.Text:
		s.beginTextDrag(page, p)
	case s.tool.Kind() == annot.Signature:
		s.placeSignature(page, p)
	default:
		a := annot.New(editor.NewID(), page, s.tool.Kind(), p, s.memory.style(s.tool.Kind()))
		s.drawing = &a
	}
}

// moveGesture extends the shape being drawn or moves the markup held.
func (s *Studio) moveGesture(page int, p geom.Point) {
	p = s.clampToPage(page, p)
	switch {
	case s.selecting != nil && s.selecting.page == page:
		s.selecting.to = p
		s.textCache.selection = pdf.SelectRange(s.textCache.runs, s.selecting.from, p)
	case s.drawing != nil && s.drawing.Page == page:
		s.drawing.Extend(p)
	case s.moving != nil && s.moving.page == page:
		a := s.moving.origin.Clone()
		a.Translate(p.Sub(s.moving.start))
		s.doc.ReplaceAnnotation(a)
	}
}

// endGesture finishes the gesture; a cancelled drag leaves no trace.
func (s *Studio) endGesture(cancelled bool) {
	if t := s.selecting; t != nil {
		s.selecting = nil
		if cancelled {
			s.textCache.selection = pdf.Selection{}
		}
		if !cancelled && s.canEdit() && !s.selectPDFText(t.page, t.from, t.to) && s.tool.Kind() == annot.Text {
			s.placeText(t.page, t.from)
		}
	}
	if d := s.drawing; d != nil {
		s.drawing = nil
		if !cancelled && !d.Degenerate() {
			s.doc.AddAnnotation(*d)
		}
	}
	if m := s.moving; m != nil {
		s.moving = nil
		if cancelled {
			s.doc.ReplaceAnnotation(m.origin)
		}
	}
}

func (s *Studio) clampToPage(page int, p geom.Point) geom.Point {
	w, h := s.doc.Doc().Pages[page].Size()
	return geom.Point{X: min(max(p.X, 0), w), Y: min(max(p.Y, 0), h)}
}
