package studio

import (
	"context"
	"testing"

	"gopdf/internal/editor"
	"gopdf/internal/pdf"
)

func TestSignedDocumentFollowsOriginalTab(t *testing.T) {
	original := editor.NewSession(&pdf.Document{}, "a.pdf", "a.pdf")
	active := editor.NewSession(&pdf.Document{}, "b.pdf", "b.pdf")
	signed := editor.NewSession(&pdf.Document{}, "a.pdf", "a.pdf")
	s := Studio{docs: []*openDoc{{session: active}, {session: original, selected: 1}}, doc: active}
	s.replaceDocument(original, signed)
	if s.doc != active || s.docs[0].session != active || s.docs[1].session != signed || s.docs[1].selected != 0 {
		t.Fatal("reopening a signed PDF affected the wrong tab")
	}
	s.docs = s.docs[:1]
	s.replaceDocument(original, signed)
	if s.doc != active || len(s.docs) != 1 {
		t.Fatal("reopened a closed tab")
	}
}

func TestOpenWaitsForSave(t *testing.T) {
	s := Studio{busy: "Saving"}
	s.openBytes(nil, "a.pdf", "a.pdf")
	s.openBytes(nil, "b.pdf", "b.pdf")
	if s.busy != "Saving" || len(s.pending) != 2 || s.pending[0].name != "a.pdf" || s.pending[1].name != "b.pdf" {
		t.Fatal("opening files interrupted the save or lost the selection order")
	}
}

func TestSearchResetCancelsPreviousScan(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	panel := searchPanel{running: true, cancel: cancel, query: "needle", results: []pdf.Match{{Page: 1}}}
	panel.reset()
	if ctx.Err() == nil || panel.running || panel.query != "" || len(panel.results) > 0 {
		t.Fatal("stale search still active")
	}
}
