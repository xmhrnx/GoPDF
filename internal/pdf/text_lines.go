package pdf

import (
	"math"
	"strings"

	"gopdf/internal/annot"
	"gopdf/internal/typeface"
)

// MuPDF breaks a line at each font change. Join adjacent variants of the
// same family so a sentence remains editable after saving and reopening.
func joinLine(runs []TextRun) []TextRun {
	var out []TextRun
	for len(runs) > 0 {
		r := runs[0]
		runs = runs[1:]
		if !r.Horizontal || len(runs) == 0 {
			out = append(out, r)
			continue
		}
		format, _ := r.format()
		var text strings.Builder
		var spans []annot.TextSpan
		for len(runs) > 0 {
			next := runs[0]
			gap := next.Bounds.Min.X - r.Bounds.Max.X
			if !next.Horizontal || math.Abs(next.Baseline-r.Baseline) > .05*r.Size ||
				math.Abs(next.Size-r.Size) > .01 || gap < -.15*r.Size || gap > .25*r.Size {
				break
			}
			k, _ := next.format()
			if format.Name() != k.Name() {
				break
			}
			if len(spans) == 0 {
				spans = append(spans, r.span(format))
				text.WriteString(r.Text)
			}
			text.WriteString(next.Text)
			spans = append(spans, next.span(k))
			r.Bounds = r.Bounds.Union(next.Bounds)
			r.centers = append(r.centers, next.centers...)
			runs = runs[1:]
		}
		if len(spans) > 0 {
			r.spans = spans
			r.Text = text.String()
		}
		out = append(out, r)
	}
	return out
}

func (r TextRun) format() (typeface.Format, bool) {
	f, matched := typeface.Match(r.Font)
	if !matched {
		f.Family = r.Font + " (PDF)"
	}
	f.Bold = f.Bold || r.bold
	return f, matched
}

func (r TextRun) span(f typeface.Format) annot.TextSpan {
	return annot.TextSpan{Text: r.Text, Style: annot.TextStyle{Bold: f.Bold, Italic: f.Italic, Color: r.Color}}
}
