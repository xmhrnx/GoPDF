package studio

import (
	"github.com/xmhrnx/giode/v2/ui/richdoc"

	"gopdf/internal/annot"
)

var formatMarks = [...]richdoc.MarkKind{richdoc.Bold, richdoc.Italic, richdoc.Underline, richdoc.Strike}

func marks(st annot.TextStyle) richdoc.Marks {
	return richdoc.Marks{Bold: st.Bold, Italic: st.Italic, Underline: st.Underline, Strike: st.Strike, Color: st.Color.Hex()}
}

func spanStyle(m richdoc.Marks, fallback annot.Color) annot.TextStyle {
	c, ok := annot.ParseHex(m.Color)
	if !ok {
		c = fallback
	}
	return annot.TextStyle{Bold: m.Bold, Italic: m.Italic, Underline: m.Underline, Strike: m.Strike, Color: c}
}

func richDocument(a annot.Annotation) *richdoc.Doc {
	d := &richdoc.Doc{}
	for _, line := range a.TextLines() {
		var b richdoc.Block
		for _, span := range line {
			b.Spans = append(b.Spans, richdoc.Span{Text: span.Text, Marks: marks(span.Style)})
		}
		d.Blocks = append(d.Blocks, b)
	}
	return d
}

func readRichText(a *annot.Annotation, d *richdoc.Doc) {
	var spans []annot.TextSpan
	for i, b := range d.Blocks {
		if i > 0 {
			st := a.TextStyle()
			if len(spans) > 0 {
				st = spans[len(spans)-1].Style
			}
			spans = append(spans, annot.TextSpan{Text: "\n", Style: st})
		}
		for _, span := range b.Spans {
			value := span.Text
			if span.Atom != nil {
				value = span.Atom.Plain()
			}
			spans = append(spans, annot.TextSpan{Text: value, Style: spanStyle(span.Marks, a.Color)})
		}
	}
	a.SetTextSpans(spans)
}

// RichEditor deletes the selection before deciding which marks to type
// with. Carry the original marks when replacing an entire line.
func selectText(field *richField, sel richdoc.Selection) {
	field.Select(sel)
	field.keepTypingStyle()
}

func (field *richField) keepTypingStyle() {
	m := field.State().Marks()
	field.State().Stored = &m
}

func (s *Studio) richField() *richField {
	if e := s.inline(); e != nil {
		return e.field
	}
	if a, ok := s.selectedAnnot(); ok && a.Kind == annot.Text && s.ui != nil {
		return s.ui.inspector.text.field
	}
	return nil
}

func (s *Studio) colorText(c annot.Color) bool {
	if field := s.richField(); field != nil {
		if s.idle() {
			field.SetColor(c.Hex(), false)
			field.Focus()
		}
		return true
	}
	return false
}
