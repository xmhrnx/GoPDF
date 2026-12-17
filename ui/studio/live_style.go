package studio

import (
	"time"

	"gopdf/internal/annot"
)

// liveWindow is how long continuous edits keep joining one undo step.
const liveWindow = 1500 * time.Millisecond

// liveGroup joins a run of quick changes to one property of the
// selection (a color dragged in the picker, a size typed digit by digit)
// into one undo step.
type liveGroup struct {
	id   int64
	prop string
	last time.Time
}

// updateSelectedLive is updateSelected for continuous controls: changes
// to prop within liveWindow of each other undo together.
func (s *Studio) updateSelectedLive(prop string, change func(*annot.Annotation) bool) {
	a, ok := s.styledAnnot()
	if !ok || !s.idle() {
		return
	}
	a = a.Clone()
	if !change(&a) || s.updateDraft(a) {
		return
	}
	g := s.live
	if g.id != a.ID || g.prop != prop || time.Since(g.last) > liveWindow {
		s.doc.BeginChange()
	}
	s.live = liveGroup{id: a.ID, prop: prop, last: time.Now()}
	s.doc.ReplaceAnnotation(a)
}
