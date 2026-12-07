package studio

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"gopdf/ui/theme"
)

// docTabStrip shows the open documents as tabs: select, close (asking
// about unsaved changes), close several, reorder, and "+" to open more.
type docTabStrip struct {
	s    *Studio
	tabs *giode.DocTabsElement
	next int // for tab IDs
}

func newDocTabStrip(s *Studio) *docTabStrip {
	t := &docTabStrip{s: s}
	t.tabs = giode.DocTabs(giode.Styles{Background: theme.Surface, Color: theme.TextColor, BorderColor: theme.Border}).
		Indicator(theme.Primary).
		OnSelect(func(id string) {
			if i := s.docIndex(id); i >= 0 {
				s.switchTo(i)
			}
		}).
		OnClose(func(id string) { s.closeDocs([]string{id}) }).
		OnCloseTabs(s.closeDocs).
		OnReorder(s.reorderDocs).
		OnNew(s.openDialog)
	return t
}

// newID returns an ID for a new tab.
func (t *docTabStrip) newID() string {
	t.next++
	return fmt.Sprintf("doc-%d", t.next)
}

// show adds d's tab, or updates it, and selects it.
func (t *docTabStrip) show(d *openDoc) {
	t.tabs.Add(giode.DocTab{ID: d.id, Title: d.session.Name, Tooltip: d.session.Path, Modified: d.session.Dirty()})
	t.tabs.Select(d.id)
}

// View returns the strip, keeping each tab's title and unsaved dot in
// step with its document.
func (t *docTabStrip) View() giode.Element {
	t.s.stash()
	for _, d := range t.s.docs {
		if tab, ok := t.tabs.Tab(d.id); ok && (tab.Title != d.session.Name || tab.Modified != d.session.Dirty()) {
			t.tabs.SetTitle(d.id, d.session.Name)
			t.tabs.SetTooltip(d.id, d.session.Path)
			t.tabs.SetModified(d.id, d.session.Dirty())
		}
	}
	return t.tabs
}
