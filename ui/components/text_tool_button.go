package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"gopdf/ui/theme"
)

// textToolButtonMinWidth keeps a short label as wide as an icon button.
const textToolButtonMinWidth = 40

// TextToolButton is a tool button that shows a short, changing label
// ("5 s") instead of an icon. Create it once; call View every frame.
type TextToolButton struct {
	label func() string
	press *giode.PressableElement
	tip   *tooltip.Tooltip
}

// NewTextToolButton returns a button showing label, explaining itself
// with tip.
func NewTextToolButton(label func() string, tip string, onClick func()) *TextToolButton {
	b := &TextToolButton{label: label}
	b.press = giode.Pressable(b.content).Label(tip).OnClick(func(giode.ClickEvent) { onClick() })
	b.tip = giode.Tooltip(b.press, tip)
	return b
}

// Hovered reports whether the pointer is over the button.
func (b *TextToolButton) Hovered() bool { return b.press.Hovered() }

// View returns the button for this frame.
func (b *TextToolButton) View() giode.Element { return b.tip }

func (b *TextToolButton) content(s giode.PressState) giode.Element {
	bg := "transparent"
	switch {
	case s.Pressed:
		bg = theme.Pressed
	case s.Hovered:
		bg = theme.Hover
	}
	return giode.Box(giode.Styles{
		MinWidth: properties.MinWidth(textToolButtonMinWidth), Height: properties.Height(toolButtonSize),
		Padding: giode.SymmetricInset(8, 0), BorderRadius: theme.Radius, Background: bg,
		Align: giode.AlignCenter, Justify: giode.JustifyCenter,
	}, giode.Text(b.label(), theme.Label))
}
