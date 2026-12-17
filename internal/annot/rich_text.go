package annot

import (
	"strings"

	"gopdf/internal/typeface"
)

// TextStyle is the formatting that can vary inside a text box. Family
// and point size are shared by the whole box.
type TextStyle struct {
	Bold, Italic, Underline, Strike bool
	Color                           Color
}

func (st TextStyle) Format(family string) typeface.Format {
	return typeface.Format{Family: family, Bold: st.Bold, Italic: st.Italic, Underline: st.Underline, Strike: st.Strike}
}

type TextSpan struct {
	Text  string
	Style TextStyle
}

func (a Annotation) TextStyle() TextStyle {
	f := a.Format
	return TextStyle{Bold: f.Bold, Italic: f.Italic, Underline: f.Underline, Strike: f.Strike, Color: a.Color}
}

// TextSpans returns immutable runs in reading order, including newlines.
func (a Annotation) TextSpans() []TextSpan {
	if len(a.Spans) > 0 {
		return a.Spans
	}
	return []TextSpan{{a.Text, a.TextStyle()}}
}

// SetTextSpans keeps plain text available for search and preserves the
// compact representation for uniformly formatted annotations.
func (a *Annotation) SetTextSpans(spans []TextSpan) {
	var text strings.Builder
	var runs []TextSpan
	start := 0
	for _, span := range spans {
		if span.Text == "" {
			continue
		}
		if n := len(runs); n == 0 || runs[n-1].Style != span.Style {
			if n > 0 {
				runs[n-1].Text = text.String()[start:]
			}
			start = text.Len()
			runs = append(runs, TextSpan{Style: span.Style})
		}
		text.WriteString(span.Text)
	}
	a.Text = text.String()
	a.Spans = nil
	if len(runs) == 0 {
		return
	}
	runs[len(runs)-1].Text = a.Text[start:]
	a.Format = runs[0].Style.Format(a.Format.Family)
	a.Color = runs[0].Style.Color
	if len(runs) > 1 {
		a.Spans = runs
	}
}

// TextLines splits at hard line breaks, retaining marks across paragraphs.
func (a Annotation) TextLines() [][]TextSpan {
	lines := [][]TextSpan{nil}
	for _, span := range a.TextSpans() {
		for {
			line, rest, more := strings.Cut(span.Text, "\n")
			if line != "" {
				i := len(lines) - 1
				lines[i] = append(lines[i], TextSpan{line, span.Style})
			}
			if !more {
				break
			}
			lines = append(lines, nil)
			span.Text = rest
		}
	}
	return lines
}
