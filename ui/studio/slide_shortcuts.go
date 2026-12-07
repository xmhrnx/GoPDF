package studio

import "github.com/xmhrnx/giode/v2"

// registerSlideShortcuts installs the keys of a running slide show for
// this frame, in place of the editor's.
func registerSlideShortcuts(s *Studio) {
	next, prev := func() { s.slideBy(1) }, func() { s.slideBy(-1) }
	last := func() { s.slideTo(s.pageCount() - 1) }
	giode.Shortcuts(
		giode.Shortcut("Right", next), giode.Shortcut("Down", next), giode.Shortcut("PageDown", next),
		giode.Shortcut("Space", next), giode.Shortcut("Enter", next), giode.Shortcut("N", next),
		giode.Shortcut("Left", prev), giode.Shortcut("Up", prev), giode.Shortcut("PageUp", prev),
		giode.Shortcut("Shift+Space", prev), giode.Shortcut("Backspace", prev),
		giode.Shortcut("Home", func() { s.slideTo(0) }), giode.Shortcut("End", last),
		giode.Shortcut("P", s.toggleSlidePlay),
		giode.Shortcut("Esc", s.stopSlideshow), giode.Shortcut("F5", s.stopSlideshow),
	)
}
