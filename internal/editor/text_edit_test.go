package editor

import (
	"testing"

	"gopdf/internal/annot"
	"gopdf/internal/geom"
	"gopdf/internal/pdf"
)

func TestTextEditUndoAndRedo(t *testing.T) {
	s := newTestSession(t, 1)
	a := annot.New(NewID(), 0, annot.Text, geom.Point{X: 72, Y: 170}, annot.DefaultStyle)
	s.AddAnnotation(a)
	original := s.Doc()
	runs, err := pdf.TextRuns(original.Data, 0)
	if err != nil || len(runs) != 1 {
		t.Fatalf("runs %v, %v", runs, err)
	}
	replacement, _ := runs[0].Draft(0)
	replacement.Text = "Revised"
	next, err := ReplaceText(s.Snapshot(), runs[0], replacement)
	if err != nil {
		t.Fatal(err)
	}
	s.Commit(next)
	if !s.Undo() || s.Doc() != original || len(s.Annots()) != 1 {
		t.Fatal("undo lost original document or pending markup")
	}
	if !s.Redo() || s.Doc() != next.Doc || len(s.Annots()) != 1 || s.Annots()[0].ID != a.ID {
		t.Fatal("redo lost replacement or pending markup")
	}
}
