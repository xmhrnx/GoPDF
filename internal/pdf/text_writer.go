package pdf

import (
	"gopdf/internal/annot"
	"gopdf/internal/typeface"
)

func textColor(cb *contentBuilder, c annot.Color) {
	r, g, b := c.Floats()
	cb.op("%s %s %s RG %s %s %s rg", num(r), num(g), num(b), num(r), num(g), num(b))
}

// A single PDF text object per line lets the viewer advance by the
// actual glyph widths, even across changes of font and drawing mode.
func writeText(cb *contentBuilder, a annot.Annotation, fonts map[typeface.Format]textFont) {
	o := a.Points[0]
	baseline := o.Y + a.FontSize*helvAscent + (a.LineHeight()-a.FontSize)/2
	for i, line := range a.TextLines() {
		if len(line) == 0 {
			continue
		}
		y := baseline + float64(i)*a.LineHeight()
		cb.op("BT")
		x := o.X
		var slanted bool
		for j, span := range line {
			f := fonts[fontKey(a, span)]
			if j == 0 || slanted != f.italic {
				shear := 0.0
				if f.italic {
					shear = .21
				}
				cb.op("1 0 %s -1 %s %s Tm", num(shear), num(x), num(y))
				slanted = f.italic
			}
			textColor(cb, span.Style.Color)
			cb.op("/%s %s Tf", f.name, num(a.FontSize))
			if f.bold {
				cb.op("%s w 2 Tr", num(a.FontSize*.03))
			} else {
				cb.op("0 Tr")
			}
			cb.op("%s Tj", f.encode(span.Text))
			x += span.Style.Format(a.Format.Family).Width(span.Text, a.FontSize)
		}
		cb.op("ET")
		decorateText(cb, a, line, y)
	}
}

func decorateText(cb *contentBuilder, a annot.Annotation, line []annot.TextSpan, y float64) {
	x := a.Points[0].X
	for _, span := range line {
		st := span.Style
		end := x + st.Format(a.Format.Family).Width(span.Text, a.FontSize)
		if st.Underline || st.Strike {
			textColor(cb, st.Color)
			cb.op("%s w 0 J", num(a.FontSize*.05))
			draw := func(y float64) { cb.op("%s %s m %s %s l S", num(x), num(y), num(end), num(y)) }
			if st.Underline {
				draw(y + .10*a.FontSize)
			}
			if st.Strike {
				draw(y - .30*a.FontSize)
			}
		}
		x = end
	}
}
