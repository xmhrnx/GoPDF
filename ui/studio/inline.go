package studio

import (
	"slices"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/richdoc"

	"gopdf/internal/annot"
	"gopdf/internal/editor"
	"gopdf/internal/geom"
	"gopdf/internal/pdf"
)

type inlineEdit struct {
	version         int
	run             pdf.TextRun
	draft, original annot.Annotation
	matched         bool
	field           *richField
	apply, cancel   *giode.ButtonElement
}

func (e *inlineEdit) changed() bool {
	return e != nil && (!slices.Equal(e.original.Spans, e.draft.Spans) || e.original.Text != e.draft.Text || e.original.Format != e.draft.Format || e.original.Color != e.draft.Color || e.original.FontSize != e.draft.FontSize)
}

func (d *openDoc) dirty() bool { return d.session.Dirty() || d.edit.changed() }

func (s *Studio) inline() *inlineEdit {
	if s.doc == nil || s.active < 0 || s.active >= len(s.docs) {
		return nil
	}
	d := s.docs[s.active]
	if d.edit != nil && d.edit.version != s.doc.Version() {
		d.edit = nil
	}
	return d.edit
}

func (s *Studio) cancelInline() {
	if e := s.inline(); e != nil && s.idle() {
		e.field.Blur()
		s.docs[s.active].edit = nil
	}
}

func (s *Studio) applyInline(then func()) {
	e := s.inline()
	if e == nil || !s.idle() {
		return
	}
	if !e.changed() {
		s.cancelInline()
		if then != nil {
			then()
		}
		return
	}
	tab := s.docs[s.active]
	snap := s.doc.Snapshot()
	a := e.draft.Clone()
	var next editor.Snapshot
	s.runBackground("Editing PDF text", func() error {
		var err error
		next, err = editor.ReplaceText(snap, e.run, a)
		return err
	}, func() {
		if tab.edit != e || tab.session.Version() != e.version {
			return
		}
		tab.session.Commit(next)
		tab.edit = nil
		if s.doc == tab.session {
			s.ui.search.reset()
			if then != nil {
				then()
			}
		}
	})
}

func (s *Studio) styledAnnot() (annot.Annotation, bool) {
	if e := s.inline(); e != nil {
		return e.draft, true
	}
	return s.selectedAnnot()
}

func (s *Studio) updateDraft(a annot.Annotation) bool {
	if e := s.inline(); e != nil {
		e.run.Align(&a)
		e.draft = a
		return true
	}
	return false
}

type textDrag struct {
	page     int
	from, to geom.Point
}

// Reuse extracted geometry until the document bytes or page change.
type textCache struct {
	version, page int
	runs          []pdf.TextRun
	selection     pdf.Selection
}

func (s *Studio) selectPDFText(page int, from, to geom.Point) bool {
	if s.hitTest(page, from) != 0 {
		return false
	}
	if !s.cacheText(page) {
		return false
	}
	r := pdf.HitText(s.textCache.runs, from)
	if r == nil {
		return false
	}
	s.selectAnnotation(0)
	s.tool = ToolSelect
	if len(s.textCache.selection.Boxes) > 1 {
		s.toasts.Show(giode.ToastInfo, "Copy selection with "+giode.FormatShortcut("Mod+C")+". Click one line to edit.")
		return true
	}
	s.textCache.selection = pdf.Selection{}
	if !r.Horizontal {
		s.textCache.selection = pdf.Selection{Text: r.Text, Boxes: []geom.Rect{r.Bounds}}
		s.toasts.Show(giode.ToastInfo, "Copy with "+giode.FormatShortcut("Mod+C")+". Editing requires horizontal text.")
		return true
	}
	s.view.inspector = true
	e := newInlineEdit(s, *r, page)
	s.docs[s.active].edit = e
	e.field.SetDoc(richDocument(e.draft))
	e.field.Focus()
	if from == to {
		selectText(e.field, richdoc.Selection{Head: e.field.Doc().End()})
	} else {
		selectText(e.field, richdoc.Selection{Anchor: richdoc.Pos{Offset: r.Caret(from.X)}, Head: richdoc.Pos{Offset: r.Caret(to.X)}})
	}
	return true
}
