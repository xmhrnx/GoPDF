package studio

import (
	"gopdf/internal/annot"
)

// current returns the style values shown: the selection's or the tool's.
func (st *styleSection) current() annot.Style {
	if a, ok := st.s.styledAnnot(); ok {
		w := a.Width
		if a.Kind == annot.Marker {
			w = a.Width / 5
		}
		return annot.Style{Format: a.Format, Color: a.Color, Width: w, FontSize: a.FontSize, Filled: a.Filled, Size: a.Box().Dx()}
	}
	k, _ := st.s.styledKind()
	return st.s.memory.style(k)
}

func (st *styleSection) color() annot.Color { return st.current().Color }

// focused reports whether one of the section's number fields has focus.
func (st *styleSection) focused() bool {
	return st.font.Field().Focused() || st.sigSize.Field().Focused()
}

// blur takes the focus from the section's number fields.
func (st *styleSection) blur() {
	st.font.Field().Blur()
	st.sigSize.Field().Blur()
}

// nearest returns the index of the value in vs closest to v.
func nearest(vs []float64, v float64) int {
	best := 0
	for i := range vs {
		if abs(vs[i]-v) < abs(vs[best]-v) {
			best = i
		}
	}
	return best
}

func abs(v float64) float64 { return max(v, -v) }
