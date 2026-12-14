package studio

import (
	"time"
)

// slideSeconds is the auto-advance interval.
func (s *Studio) slideSeconds() int {
	if v := s.memory.prefs.SlideSeconds; v > 0 {
		return v
	}
	return defaultSlideSeconds
}

// cycleSlideInterval moves to the next auto-advance interval.
func (s *Studio) cycleSlideInterval() {
	cur, next := s.slideSeconds(), slideIntervals[0]
	for i, v := range slideIntervals {
		if v == cur {
			next = slideIntervals[(i+1)%len(slideIntervals)]
		}
	}
	s.memory.setSlideSeconds(s, next)
	s.scheduleSlide()
}

// toggleSlidePlay starts or pauses advancing on its own.
func (s *Studio) toggleSlidePlay() {
	if s.slides.page >= s.pageCount() {
		s.slides.page = 0
	}
	s.slides.playing = !s.slides.playing
	s.scheduleSlide()
}

// scheduleSlide restarts the auto-advance timer for the current slide.
func (s *Studio) scheduleSlide() {
	s.slides.hint = false
	s.slides.tick++
	if !s.slides.on || !s.slides.playing {
		return
	}
	tick := s.slides.tick
	time.AfterFunc(time.Duration(s.slideSeconds())*time.Second, func() {
		s.win.Post(func() {
			if s.slides.on && s.slides.playing && s.slides.tick == tick {
				s.slideBy(1)
			}
		})
	})
}
