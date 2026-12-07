package studio

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"gopdf/ui/components"
	"gopdf/ui/theme"
)

// menuRowHeight is the height of the menu row, in dp.
const menuRowHeight = 34

// menuRow sits under the system's title bar: the menus, which open on
// hover once one is open, and the theme and inspector switches.
type menuRow struct {
	s     *Studio
	menus *menus
	items []giode.Element
	theme *components.ToolButton
	panel *components.ToolButton
}

func newMenuRow(s *Studio) *menuRow {
	r := &menuRow{s: s, menus: newMenus(s)}
	r.theme = components.NewToolButton("moon", "Toggle dark mode", theme.ToggleMode).Compact()
	r.panel = components.NewToolButton("panel-right", "Toggle inspector", s.toggleInspector).Compact().
		Active(func() bool { return s.view.inspector }).Enabled(s.hasDoc)
	bar := giode.MenuBar().OpenOnHover(true)
	m := r.menus
	for _, it := range []struct {
		menu  *menu.Menu
		label string
	}{{m.file, "File"}, {m.edit, "Edit"}, {m.view, "View"}, {m.page, "Page"}, {m.tools, "Tools"}, {m.help, "Help"}} {
		r.items = append(r.items, bar.Add(it.menu, components.MenuLabel(it.label)))
	}
	return r
}

// panels are the menus' drop-down panels, laid out with the overlays.
func (r *menuRow) panels() []giode.Element {
	m := r.menus
	return []giode.Element{m.file, m.edit, m.view, m.page, m.tools, m.help}
}

// View returns the row for this frame.
func (r *menuRow) View() giode.Element {
	icon := "moon"
	if theme.IsDark() {
		icon = "sun"
	}
	r.theme.SetIcon(icon)
	row := giode.Row(giode.Styles{
		Width: -1, Height: menuRowHeight, Align: giode.AlignCenter, Justify: giode.JustifySpaceBetween,
		Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(6, 0), Background: theme.Surface,
	},
		giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, r.items...),
		giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, r.theme.View(), r.panel.View()),
	)
	return giode.Stack(giode.Styles{Width: -1}, row, components.HRule())
}
