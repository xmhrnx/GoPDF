package studio

import (
	"gopdf/internal/annot"
	"gopdf/internal/pdf"
)

func (s *Studio) activeEditor() *richField {
	if f := s.richField(); f != nil && (s.inline() != nil || s.ui.inspector.text.onPage || f.Focused()) {
		return f
	}
	return nil
}

func (s *Studio) undo() {
	if f := s.activeEditor(); f != nil && s.idle() && f.CanUndo() {
		f.Undo()
		return
	}
	if s.canEdit() && s.doc.Undo() {
		s.afterHistoryJump()
	}
}

func (s *Studio) redo() {
	if f := s.activeEditor(); f != nil && s.idle() && f.CanRedo() {
		f.Redo()
		return
	}
	if s.canEdit() && s.doc.Redo() {
		s.afterHistoryJump()
	}
}

func (s *Studio) afterHistoryJump() {
	if _, ok := s.doc.Annotation(s.selected); !ok {
		s.selected = 0
	}
	s.ui.inspector.syncText()
}

// deleteSelected removes the selected annotation.
func (s *Studio) deleteSelected() {
	if s.canEdit() && s.selected != 0 {
		s.doc.DeleteAnnotation(s.selected)
		s.selected = 0
	}
}

// setTool switches tools; Escape-like behavior when choosing Select twice.
func (s *Studio) setTool(t Tool) {
	if s.inline().changed() {
		s.applyInline(func() { s.setTool(t) })
		return
	}
	s.cancelInline()
	s.textCache.selection = pdf.Selection{}
	s.tool = t
	if t != ToolSelect {
		s.selected = 0
	}
}

// selectedAnnot returns the selected annotation.
func (s *Studio) selectedAnnot() (annot.Annotation, bool) {
	if s.doc == nil || s.selected == 0 {
		return annot.Annotation{}, false
	}
	return s.doc.Annotation(s.selected)
}

// selectAnnotation selects id and keeps the inspector's text in step.
func (s *Studio) selectAnnotation(id int64) {
	if id != 0 {
		s.cancelInline()
	}
	if id != s.selected {
		s.ui.viewer.blurFields()
	}
	s.selected = id
	s.ui.inspector.syncText()
}

// escape cancels the current gesture, then the selection, then the tool.
func (s *Studio) escape() {
	s.textCache.selection = pdf.Selection{}
	switch {
	case s.drawing != nil:
		s.drawing = nil
	case s.selected != 0:
		s.selected = 0
	default:
		s.tool = ToolSelect
	}
}

// escapeKey leaves a text field first, then works as escape.
func (s *Studio) escapeKey() {
	if s.inline() != nil {
		s.cancelInline()
		return
	}
	if s.ui.inspector.text.onPage {
		s.ui.inspector.text.finish()
		return
	}
	if s.ui.editingText() {
		s.ui.viewer.blurFields()
		return
	}
	s.escape()
}
