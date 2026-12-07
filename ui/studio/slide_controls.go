package studio

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"gopdf/ui/components"
	"gopdf/ui/theme"
)

// slideControls is the floating bar of a slide show: previous, the
// slide number, next, auto-advance and exit.
type slideControls struct {
	s        *Studio
	prev     *components.ToolButton
	next     *components.ToolButton
	play     *components.ToolButton
	interval *components.TextToolButton
	exit     *components.ToolButton
}

func newSlideControls(s *Studio) *slideControls {
	c := &slideControls{s: s}
	c.prev = components.NewToolButton("chevron-left", "Previous  (←)", func() { s.slideBy(-1) }).
		Enabled(func() bool { return s.slides.page > 0 })
	c.next = components.NewToolButton("chevron-right", "Next  (→)", func() { s.slideBy(1) })
	c.play = components.NewToolButton("play", "Play automatically  (P)", s.toggleSlidePlay).
		Active(func() bool { return s.slides.playing })
	c.interval = components.NewTextToolButton(func() string { return fmt.Sprintf("%d s", s.slideSeconds()) },
		"Time per slide", s.cycleSlideInterval)
	c.exit = components.NewToolButton("x", "End slide show  (Esc)", s.stopSlideshow)
	return c
}

// hovered reports whether the pointer is over one of the buttons,
// which the strip beneath doesn't count as its own hover.
func (c *slideControls) hovered() bool {
	return c.prev.Hovered() || c.next.Hovered() || c.play.Hovered() || c.interval.Hovered() || c.exit.Hovered()
}

// View returns the bar for this frame.
func (c *slideControls) View() giode.Element {
	if c.s.slides.playing {
		c.play.SetIcon("pause")
	} else {
		c.play.SetIcon("play")
	}
	n := c.s.pageCount()
	label := fmt.Sprintf("%d / %d", min(c.s.slides.page+1, n), n)
	if c.s.slides.page >= n {
		label = "End"
	}
	return giode.Row(giode.Styles{
		Gap: 2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.UniformInset(4),
		Background: theme.Surface, BorderRadius: theme.RadiusLarge, BorderWidth: 1, BorderColor: theme.Border,
		BoxShadow: giode.BoxShadow{Y: 6, Blur: 24, Color: "#00000059"},
	},
		c.prev.View(),
		giode.Box(giode.Styles{MinWidth: 64, Justify: giode.JustifyCenter, Align: giode.AlignCenter},
			giode.Text(label, theme.Label)),
		c.next.View(), components.VDivider(20),
		c.play.View(), c.interval.View(), components.VDivider(20),
		c.exit.View(),
	)
}
