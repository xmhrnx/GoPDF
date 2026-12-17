package studio

import (
	"context"
	"fmt"
	"maps"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"gopdf/internal/editor"
	"gopdf/internal/pdf"
)

// save writes the document back to its file, or asks where to save it.
func (s *Studio) save() {
	s.saveThen(nil)
}

// saveThen saves and runs then once the file is written.
func (s *Studio) saveThen(then func()) {
	if s.inline() != nil {
		s.applyInline(func() { s.saveThen(then) })
		return
	}
	if !s.canEdit() {
		return
	}
	if s.doc.Path == "" {
		s.saveAsThen(then)
		return
	}
	s.prepareSave(func() {
		path := s.doc.Path
		s.writeDocument(func(data []byte) (string, error) { return path, writeFileAtomic(path, data) }, then)
	})
}

// saveAs asks for a location and writes the document there.
func (s *Studio) saveAs() { s.saveAsThen(nil) }

func (s *Studio) saveAsThen(then func()) {
	if s.inline() != nil {
		s.applyInline(func() { s.saveAsThen(then) })
		return
	}
	if !s.canEdit() {
		return
	}
	s.prepareSave(func() {
		name := s.doc.Name
		s.writeDocument(func(data []byte) (string, error) {
			w, err := files.Save(context.Background(), s.win, name)
			if err != nil {
				return "", err
			}
			return writeAndClose(w, data)
		}, then)
	})
}

// prepareSave unlocks the digital IDs the document's signatures need and
// confirms breaking existing signatures, then runs write.
func (s *Studio) prepareSave(write func()) {
	for _, id := range editor.SealIDs(s.doc.Snapshot()) {
		if s.ids.unlocked[id] != nil {
			continue
		}
		info, ok := s.ids.info(id)
		if !ok {
			s.toasts.Show(giode.ToastError, "A signature uses a digital ID that was deleted. Choose another ID for it.")
			return
		}
		s.ui.unlockID.ask(info, func() { s.prepareSave(write) })
		return
	}
	if n := s.doc.SignaturesAtRisk(); n > 0 {
		s.ui.confirm.ask("shield-alert", "Invalidate signatures?",
			fmt.Sprintf("This document has %d digital signature(s). Saving your changes rewrites the file, and the signatures will no longer be valid.", n),
			"Save Anyway", write)
		return
	}
	write()
}

// writeDocument exports the document in the background and hands the
// bytes to put, which writes them and returns the path, if known.
func (s *Studio) writeDocument(put func([]byte) (string, error), then func()) {
	session := s.doc
	snap, sec := session.Snapshot(), session.Security
	signers := maps.Clone(s.ids.unlocked)
	sealed := len(editor.SealIDs(snap)) > 0
	var (
		path   string
		signed *pdf.Document
	)
	s.runBackground("Saving", func() error {
		data, err := editor.Export(snap, sec, signers)
		if err != nil {
			return err
		}
		// Validate the signed PDF before replacing the original.
		if sealed {
			signed, err = pdf.Open(data, sec.UserPassword)
			if err != nil {
				return fmt.Errorf("reopen signed PDF: %w", err)
			}
		}
		path, err = put(data)
		return err
	}, func() {
		session.MarkSaved(path)
		if path != "" {
			s.recents.add(s, path, snap.Doc.PageCount())
		}
		s.toasts.Show(giode.ToastSuccess, "Saved "+session.Name)
		if signed != nil && (then == nil || s.doc != session) {
			s.replaceDocument(session, openedSession(signed, path, session.Name, sec.UserPassword))
		}
		if then != nil && s.doc == session {
			then()
		}
	})
}

// exportFile writes data produced in the background to a file the user
// picks, suggesting name.
func (s *Studio) exportFile(label, name string, produce func() ([]byte, error)) {
	if !s.canEdit() {
		return
	}
	s.runBackground(label, func() error {
		data, err := produce()
		if err != nil {
			return err
		}
		w, err := files.Save(context.Background(), s.win, name)
		if err != nil {
			return err
		}
		_, err = writeAndClose(w, data)
		return err
	}, func() { s.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Exported %s", name)) })
}
