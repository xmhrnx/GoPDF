package studio

import (
	"gopdf/internal/editor"
	"gopdf/internal/pdf"
)

// openDoc is one open document and how it was being viewed, kept while
// another document is active.
type openDoc struct {
	id       string // its tab's ID
	session  *editor.Session
	edit     *inlineEdit
	renderer *pdf.Renderer
	rendered int
	outline  []pdf.OutlineItem
	selected int64
	zoom     float64
	fitWidth bool
	current  int
}

// addDocument opens session beside the others and shows it; a file
// already open is shown instead of opened twice.
func (s *Studio) addDocument(session *editor.Session) {
	for i, d := range s.docs {
		if session.Path != "" && d.session.Path == session.Path {
			s.switchTo(i)
			return
		}
	}
	s.stash()
	d := &openDoc{id: s.ui.tabs.newID(), session: session, zoom: 1, fitWidth: true}
	s.docs = append(s.docs, d)
	s.ui.tabs.show(d)
	s.active = -1
	s.switchTo(len(s.docs) - 1)
	s.recents.add(s, session.Path, session.Doc().PageCount())
}

// replaceDocument refreshes only the tab that was signed. It may have
// moved, become inactive or closed while the file was being written.
func (s *Studio) replaceDocument(original, session *editor.Session) {
	if s.doc != original {
		for _, d := range s.docs {
			if d.session != original {
				continue
			}
			if d.renderer != nil {
				d.renderer.Close()
			}
			d.session, d.renderer, d.outline, d.selected = session, nil, nil, 0
			break
		}
		return
	}
	s.dropRenderer()
	i := s.active
	d := &openDoc{id: s.docs[i].id, session: session, zoom: s.view.zoom, fitWidth: s.view.fitWidth, current: s.view.current}
	s.docs[i] = d
	s.ui.tabs.show(d)
	s.active = -1
	s.switchTo(i)
}

// switchTo makes document i the active one.
func (s *Studio) switchTo(i int) {
	if i < 0 || i >= len(s.docs) || i == s.active {
		return
	}
	s.stash()
	s.active = i
	d := s.docs[i]
	s.doc, s.renderer, s.rendered, s.outline = d.session, d.renderer, d.rendered, d.outline
	s.selected, s.drawing, s.moving = d.selected, nil, nil
	s.selecting = nil
	s.view.zoom, s.view.fitWidth, s.view.current = d.zoom, d.fitWidth, d.current
	if s.renderer != nil {
		s.pages.SetRenderer(s.renderer, s.rendered)
		s.thumbs.SetRenderer(s.renderer, s.rendered)
	}
	s.ui.search.reset()
	s.ui.inspector.syncText()
	s.ui.viewer.scrollTo(d.current)
	s.ui.tabs.tabs.Select(d.id)
}

// stash keeps the active document's view state in its openDoc.
func (s *Studio) stash() {
	if s.active < 0 || s.active >= len(s.docs) {
		return
	}
	d := s.docs[s.active]
	d.session, d.renderer, d.rendered, d.outline = s.doc, s.renderer, s.rendered, s.outline
	d.selected = s.selected
	d.zoom, d.fitWidth, d.current = s.view.zoom, s.view.fitWidth, s.view.current
}
