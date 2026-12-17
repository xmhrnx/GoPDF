package pdf

import "gopdf/internal/annot"

func writeText(cb *contentBuilder, a annot.Annotation, f textFont) {
	o := a.Points[0]
	baseline := o.Y + a.FontSize*helvAscent + (a.LineHeight()-a.FontSize)/2
	shear := 0.0
	if f.italic {
		shear = .21
	}
	if f.bold {
		cb.op("%s w", num(a.FontSize*.03))
	}
	cb.op("BT /%s %s Tf", f.name, num(a.FontSize))
	if f.bold {
		cb.op("2 Tr")
	}
	for i, line := range a.Lines() {
		y := baseline + float64(i)*a.LineHeight()
		cb.op("1 0 %s -1 %s %s Tm %s Tj", num(shear), num(o.X), num(y), f.encode(line))
	}
	cb.op("ET")
	if !a.Format.Underline && !a.Format.Strike {
		return
	}
	cb.op("%s w", num(a.FontSize*.05))
	for i, line := range a.Lines() {
		y := baseline + float64(i)*a.LineHeight()
		end := o.X + a.Format.Width(line, a.FontSize)
		draw := func(y float64) { cb.op("%s %s m %s %s l S", num(o.X), num(y), num(end), num(y)) }
		if a.Format.Underline {
			draw(y + .10*a.FontSize)
		}
		if a.Format.Strike {
			draw(y - .30*a.FontSize)
		}
	}
}
