package studio

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2/system/files"

	"gopdf/internal/editor"
	"gopdf/internal/pdf"
)

// pendingOpen is an encrypted file waiting for its password.
type pendingOpen struct {
	data     []byte
	path     string
	name     string
	password string
}

// openDialog asks for PDFs and opens each beside the open documents.
func (s *Studio) openDialog() {
	go func() {
		files, err := files.Pick(context.Background(), s.win, files.PickOptions{Types: []string{"pdf"}, Multiple: true})
		if err != nil {
			s.win.Post(func() { s.showError(err) })
			return
		}
		for _, f := range files {
			data, err := io.ReadAll(f)
			f.Close()
			s.win.Post(func() {
				if err != nil {
					s.showError(err)
					return
				}
				s.openBytes(data, f.Path, f.Name)
			})
		}
	}()
}

// openPath opens the file at path.
func (s *Studio) openPath(path string) {
	go func() {
		data, err := os.ReadFile(path)
		s.win.Post(func() {
			if err != nil {
				s.showError(err)
				return
			}
			s.openBytes(data, path, filepath.Base(path))
		})
	}()
}

// Queue multi-file opens behind active edits, saves and password prompts.
func (s *Studio) openBytes(data []byte, path, name string) {
	s.pending = append(s.pending, pendingOpen{data: data, path: path, name: name})
	s.openNext()
}

func (s *Studio) openNext() {
	if len(s.pending) == 0 || !s.idle() || s.ui.password.open {
		return
	}
	next := s.pending[0]
	s.pending[0] = pendingOpen{}
	s.pending = s.pending[1:]
	s.parseDocument(next)
}

func (s *Studio) parseDocument(next pendingOpen) {
	var doc *pdf.Document
	s.runBackground("Opening "+next.name, func() error {
		var err error
		doc, err = pdf.Open(next.data, next.password)
		if errors.Is(err, pdf.ErrPassword) {
			doc = nil
			return nil
		}
		return err
	}, func() {
		if doc == nil {
			wrong := next.password != ""
			next.password = ""
			s.ui.password.ask(next, wrong)
			return
		}
		s.addDocument(openedSession(doc, next.path, next.name, next.password))
	})
}

func openedSession(doc *pdf.Document, path, name, password string) *editor.Session {
	session := editor.NewSession(doc, path, name)
	if doc.Encrypted {
		session.Security = editor.Security{UserPassword: password}
	}
	return session
}

// closeDocument closes the active document, asking about unsaved work.
func (s *Studio) closeDocument() { s.closeActive(nil) }
