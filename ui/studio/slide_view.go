package studio

import (
	"math"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Slide show layout, in dp.
const (
	slideRevealHeight = 140 // the bottom strip that shows the controls while hovered
	slideControlsGap  = 28  // between the controls and the bottom edge
)

// slideBackdrop is the color around the slide.
const slideBackdrop = "#000000"

// slideView is the full-screen slide show: the page fitted to the
// screen, a click to advance, and the controls along the bottom.
type slideView struct {
	s        *Studio
	press    *giode.PressableElement // the slide: click for next, right-click for previous
	reveal   *giode.PressableElement // the bottom strip
	controls *slideControls
	fade     *giode.TransitionElement // shows and hides the controls
}

func newSlideView(s *Studio) *slideView {
	v := &slideView{s: s, controls: newSlideControls(s)}
	v.fade = giode.Transition(giode.Box(giode.Styles{}), giode.FadeUp, giode.TransitionFast, giode.EaseOut).Hidden()
	v.press = giode.Pressable(func(giode.PressState) giode.Element { return giode.Raw(v.layout) }).
		Label("Slide").Focusable(false).
		Styles(giode.Styles{Width: -1, Height: -1}).
		OnClick(func(giode.ClickEvent) { s.slideBy(1) }).
		OnSecondaryClick(func(giode.ClickEvent) { s.slideBy(-1) })
	v.reveal = giode.Pressable(v.revealContent).Label("Slide show controls").Focusable(false).
		Styles(giode.Styles{Width: -1, Height: slideRevealHeight}).
		OnClick(func(giode.ClickEvent) { s.slideBy(1) })
	return v
}

// View returns the slide show for this frame.
func (v *slideView) View() giode.Element {
	overlay := giode.Stack(giode.Styles{
		Position: giode.PositionAbsolute, Top: giode.Flush, Left: giode.Flush,
		Width: -1, Height: -1, Justify: giode.JustifyEnd,
	}, v.reveal)
	return giode.Box(giode.Styles{Width: -1, Height: -1, Background: slideBackdrop}, v.press, overlay)
}

func (v *slideView) revealContent(st giode.PressState) giode.Element {
	v.fade.Child(v.controls.View())
	v.fade.SetVisible(st.Hovered || v.controls.hovered() || v.s.slides.hint)
	return giode.Stack(giode.Styles{
		Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyEnd,
		Padding: giode.Inset{Bottom: slideControlsGap},
	}, v.fade)
}

// layout fits the slide into the space it is given.
func (v *slideView) layout(gtx giode.Context) giode.Dimensions {
	w, h := float64(giode.PxToDp(gtx.Constraints.Max.X)), float64(giode.PxToDp(gtx.Constraints.Max.Y))
	return giode.Box(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		v.slide(w, h)).Layout(gtx)
}

// slide is the current page scaled to fit w x h dp, or the closing
// screen after the last page.
func (v *slideView) slide(w, h float64) giode.Element {
	s := v.s
	n := s.pageCount()
	if s.slides.page >= n {
		return giode.Text("End of slide show. Click to exit.", giode.Styles{FontSize: 15, Color: "#9ca3af"})
	}
	p := s.slides.page
	pw, ph := s.doc.Doc().Pages[p].Size()
	z := math.Min(w/pw, h/ph)
	if p+1 < n { // render the next slide ahead, so it shows at once
		nw, nh := s.doc.Doc().Pages[p+1].Size()
		s.pages.Get(pageKey(s, p+1, nw, nh, math.Min(w/nw, h/nh)))
	}
	iw, ih := int(math.Round(pw*z)), int(math.Round(ph*z))
	kids := append([]giode.Element{pageImage(s, p, iw, ih, pw, ph, z), markupLayer(s, p, iw, ih, z)},
		textMarkup(s, p, z)...)
	return giode.Box(giode.Styles{Width: properties.Width(iw), Height: properties.Height(ih), Background: "#ffffff"}, kids...)
}
