package pdf

import (
	"strings"
	"testing"

	"gopdf/internal/annot"
	"gopdf/internal/geom"
)

func TestMixedTextRoundTrip(t *testing.T) {
	for _, family := range []string{"Helvetica", "Go Mono"} {
		t.Run(family, func(t *testing.T) {
			a := annot.New(1, 0, annot.Text, geom.Point{X: 60, Y: 180}, annot.DefaultStyle)
			a.Format.Family = family
			red := annot.Swatches[1]
			a.SetTextSpans([]annot.TextSpan{
				{Text: "Café "},
				{Text: "one", Style: annot.TextStyle{Bold: true, Color: red}},
				{Text: " two", Style: annot.TextStyle{Italic: true}},
				{Text: " three"},
			})
			d, err := Flatten(samplePDF(1), []annot.Annotation{a})
			if err != nil {
				t.Fatal(err)
			}
			check := func(data []byte) (TextRun, annot.Annotation) {
				runs, err := TextRuns(data, 0)
				if err != nil || len(runs) != 2 {
					t.Fatalf("expected two editable lines, got %+v, %v", runs, err)
				}
				b, _ := runs[1].Draft(0)
				if b.Text != a.Text || len(b.Spans) != 4 || b.Spans[0].Style.Bold || !b.Spans[1].Style.Bold || b.Spans[1].Style.Color != red || !b.Spans[2].Style.Italic || b.Spans[3].Style.Italic {
					t.Fatalf("styles lost: %+v", b)
				}
				return runs[1], b
			}
			r, b := check(d)
			b.Spans[1].Text = "changed"
			b.SetTextSpans(b.Spans)
			a.Text = b.Text
			out, err := ReplaceText(d, r, b)
			if err != nil {
				t.Fatal(err)
			}
			check(out)
			text, err := mustRenderer(t, out).Text(0)
			if err != nil || !strings.Contains(text, b.Text) || strings.Contains(text, "one") {
				t.Fatalf("text %q, %v", text, err)
			}
		})
	}
}
