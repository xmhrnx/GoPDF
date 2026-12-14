package studio

// closeActive closes the active document, asking about unsaved changes,
// and shows its neighbor, or the welcome screen after the last one.
func (s *Studio) closeActive(then func()) {
	if s.doc == nil {
		if then != nil {
			then()
		}
		return
	}
	s.guardUnsaved(func() {
		s.ui.search.reset()
		s.dropRenderer()
		i := s.active
		id := s.docs[i].id
		s.docs = append(s.docs[:i], s.docs[i+1:]...)
		s.active, s.doc, s.selected, s.drawing, s.moving = -1, nil, 0, nil, nil
		s.ui.tabs.tabs.Remove(id) // selects the neighbor through OnSelect
		if len(s.docs) > 0 && s.active < 0 {
			s.switchTo(min(i, len(s.docs)-1))
		}
		if then != nil {
			then()
		}
	})
}

// closeAll closes every document, asking about each one's unsaved
// changes, then runs then.
func (s *Studio) closeAll(then func()) {
	if len(s.docs) == 0 {
		then()
		return
	}
	s.closeActive(func() { s.closeAll(then) })
}

// cycleDocuments shows the next (dir 1) or previous (dir -1) tab.
func (s *Studio) cycleDocuments(dir int) {
	if len(s.docs) > 1 {
		s.ui.tabs.tabs.SelectNext(dir)
	}
}

// docIndex returns the index of the document whose tab is id, or -1.
func (s *Studio) docIndex(id string) int {
	for i, d := range s.docs {
		if d.id == id {
			return i
		}
	}
	return -1
}

// closeDocs closes the documents of tabs ids one after another, asking
// about each one's unsaved changes; cancelling stops there.
func (s *Studio) closeDocs(ids []string) {
	if len(ids) == 0 {
		return
	}
	i := s.docIndex(ids[0])
	if i < 0 {
		s.closeDocs(ids[1:])
		return
	}
	s.switchTo(i)
	s.closeActive(func() { s.closeDocs(ids[1:]) })
}

// reorderDocs follows the tabs dragged into a new order.
func (s *Studio) reorderDocs(ids []string) {
	s.stash()
	active := ""
	if s.active >= 0 {
		active = s.docs[s.active].id
	}
	ordered := make([]*openDoc, 0, len(s.docs))
	for _, id := range ids {
		if i := s.docIndex(id); i >= 0 {
			ordered = append(ordered, s.docs[i])
		}
	}
	s.docs = ordered
	s.active = s.docIndex(active)
}

// anyDirty reports whether an open document has unsaved changes.
func (s *Studio) anyDirty() bool {
	s.stash()
	for _, d := range s.docs {
		if d.session.Dirty() {
			return true
		}
	}
	return false
}
