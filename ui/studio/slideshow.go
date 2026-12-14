package studio

import (
	"time"

	"github.com/xmhrnx/giode/v2"
)

// slideHintDelay is how long the controls show when a slide show starts.
const slideHintDelay = 2500 * time.Millisecond

// defaultSlideSeconds is the auto-advance interval until one is chosen.
const defaultSlideSeconds = 5

// slideIntervals are the auto-advance choices, in seconds.
var slideIntervals = []int{3, 5, 10, 20, 30}

// slideshow is a full-screen presentation of the active document, one
// page at a time. Page equal to the page count is the closing black
// screen.
type slideshow struct {
	on         bool
	page       int
	playing    bool  // advancing on its own every interval
	hint       bool  // the controls show for a moment at the start
	tick       int   // invalidates timers from earlier slides
	entered    bool  // the slide show made the window fullscreen
	fullscreen bool  // the window has reported fullscreen since then
	restore    int64 // the markup selected before, selected again afterwards
}

// startSlideshow presents the active document from page from.
func (s *Studio) startSlideshow(from int) {
	if !s.hasDoc() || s.slides.on {
		return
	}
	s.ui.viewer.blurFields()
	s.drawing, s.moving = nil, nil
	s.slides = slideshow{on: true, tick: s.slides.tick + 1, page: min(max(from, 0), s.pageCount()-1)}
	s.slides.restore, s.selected = s.selected, 0
	s.slides.hint = true
	tick := s.slides.tick
	time.AfterFunc(slideHintDelay, func() {
		s.win.Post(func() {
			if s.slides.tick == tick {
				s.slides.hint = false
			}
		})
	})
	if !s.win.Fullscreen() {
		s.slides.entered = true
		s.win.SetFullscreen(true)
	}
	s.win.Post(func() {})
}

// stopSlideshow ends the presentation and returns to the page it
// stopped at.
func (s *Studio) stopSlideshow() {
	if !s.slides.on {
		return
	}
	last := min(s.slides.page, s.pageCount()-1)
	if s.slides.entered && s.win.Fullscreen() {
		s.win.SetFullscreen(false)
	}
	s.selected = s.slides.restore
	s.slides = slideshow{tick: s.slides.tick + 1}
	s.goToPage(last)
}

// OnWindowState ends the slide show when the user leaves the full
// screen it entered (the system's own key or button).
func (s *Studio) OnWindowState(st giode.WindowState) {
	if !s.slides.on || !s.slides.entered {
		return
	}
	if st == giode.WindowFullscreen {
		s.slides.fullscreen = true
		return
	}
	if s.slides.fullscreen {
		s.slides.entered = false // already windowed: don't toggle it again
		s.stopSlideshow()
	}
}

// slideTo shows page p, the closing screen after the last page, and
// ends the show when moving past it.
func (s *Studio) slideTo(p int) {
	n := s.pageCount()
	switch {
	case p > n:
		s.stopSlideshow()
		return
	case p < 0:
		p = 0
	}
	s.slides.page = p
	if p == n {
		s.slides.playing = false
	}
	s.scheduleSlide()
}

func (s *Studio) slideBy(d int) { s.slideTo(s.slides.page + d) }
