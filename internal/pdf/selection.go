package pdf

import (
	"math"
	"strings"

	"gopdf/internal/geom"
)

type Selection struct {
	Text  string
	Boxes []geom.Rect
}

// SelectRange follows the PDF's extraction order from one caret to another.
func SelectRange(runs []TextRun, from, to geom.Point) Selection {
	start := HitText(runs, from)
	if start == nil {
		return Selection{}
	}
	end := HitText(runs, to)
	if end == nil {
		// A drag often finishes in the margin beyond the final word.
		distance := math.Inf(1)
		for i, r := range runs {
			d := math.Abs(to.Y - r.Baseline + .35*r.Size)
			if d < distance {
				end = &runs[i]
				distance = d
			}
		}
	}
	if end == nil {
		return Selection{}
	}
	first, last := 0, 0
	for i := range runs {
		if &runs[i] == start {
			first = i
		}
		if &runs[i] == end {
			last = i
		}
	}
	if first > last || first == last && from.X > to.X {
		first, last = last, first
		from, to = to, from
	}
	var out Selection
	var text strings.Builder
	for i := first; i <= last; i++ {
		r := runs[i]
		chars := []rune(r.Text)
		lo, hi := 0, len(chars)
		if i == first && r.Horizontal {
			lo = r.Caret(from.X)
		}
		if i == last && r.Horizontal {
			hi = r.Caret(to.X)
		}
		if lo >= hi {
			continue
		}
		b := r.Bounds
		if lo > 0 {
			b.Min.X = (r.centers[lo] + r.centers[lo-1]) / 2
		}
		if hi < len(chars) {
			b.Max.X = (r.centers[hi] + r.centers[hi-1]) / 2
		}
		out.Boxes = append(out.Boxes, b)
		if text.Len() > 0 && math.Abs(r.Baseline-runs[i-1].Baseline) > .25*r.Size {
			text.WriteByte('\n')
		}
		text.WriteString(string(chars[lo:hi]))
	}
	out.Text = text.String()
	return out
}
