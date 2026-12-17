package pdf

import (
	"strings"
	"testing"

	"gopdf/internal/annot"
	"gopdf/internal/geom"
	"gopdf/internal/typeface"
)

func TestEditRun(t *testing.T) {
	d := samplePDF(2)
	runs, e := TextRuns(d, 0)
	if e != nil {
		t.Fatal(e)
	}
	r := HitText(runs, geom.Point{X: 80, Y: 71})
	if r == nil || r.Text != "Page 1" || r.Caret(160) != 4 {
		t.Fatalf("%+v", runs)
	}
	a, ok := r.Draft(0)
	if !ok || a.FontSize != 36 || a.Format.Name() != "Helvetica" {
		t.Fatal(a)
	}
	a.Text = "Edited"
	out, e := ReplaceText(d, *r, a)
	if e != nil {
		t.Fatal(e)
	}
	edited, e := TextRuns(out, 0)
	if e != nil || len(edited) != 1 || edited[0].Font != r.Font || edited[0].Text != "Edited" || edited[0].Baseline != r.Baseline {
		t.Fatalf("%+v %v", edited, e)
	}
	page2, _ := mustRenderer(t, out).Text(1)
	if !strings.Contains(page2, "Page 2") {
		t.Fatal(page2)
	}
	if _, e := ReplaceText(out, *r, a); e == nil {
		t.Fatal("stale replacement accepted")
	}
}

func TestEmbeddedFormats(t *testing.T) {
	for _, name := range []string{"Go", "Go Mono", "Times", "Courier", "Helvetica"} {
		t.Run(name, func(t *testing.T) {
			a := annot.New(1, 0, annot.Text, geom.Point{X: 70, Y: 150}, annot.DefaultStyle)
			a.Format = typeface.Format{Family: name, Bold: true, Italic: true, Underline: true, Strike: true}
			a.Text = "Héllo"
			if strings.HasPrefix(name, "Go") {
				a.Text += " ΩЖ"
			}
			d, e := Flatten(samplePDF(1), []annot.Annotation{a})
			if e != nil {
				t.Fatal(e)
			}
			runs, e := TextRuns(d, 0)
			if e != nil || len(runs) != 2 || runs[1].Text != a.Text {
				t.Fatalf("%+v %v", runs, e)
			}
			b, found := runs[1].Draft(0)
			if !found || !b.Format.Bold || !b.Format.Italic || b.Format.Name() != name {
				t.Fatalf("%s %+v", runs[1].Font, b.Format)
			}
		})
	}
}

func TestEmbeddedDocumentFont(t *testing.T) {
	a := annot.New(1, 0, annot.Text, geom.Point{X: 60, Y: 180}, annot.DefaultStyle)
	a.Format.Family = "Go Mono"
	a.Text = "Abc Ω"
	d, err := Flatten(samplePDF(1), []annot.Annotation{a})
	if err != nil {
		t.Fatal(err)
	}
	runs, err := TextRuns(d, 0)
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs %v, %v", runs, err)
	}
	// Choose the PDF resource explicitly, as when no local copy is available.
	r := runs[1]
	a.Format.Family = r.Font + " (PDF)"
	a.Text = "Ω cbA"
	out, err := ReplaceText(d, r, a)
	if err != nil {
		t.Fatal(err)
	}
	got, err := TextRuns(out, 0)
	if err != nil || len(got) != 2 || got[1].Font != r.Font || got[1].Text != a.Text {
		t.Fatalf("reused font %v, %v", got, err)
	}
	a.Text = "New glyphs"
	out, err = ReplaceText(d, r, a)
	if err != nil {
		t.Fatal(err)
	}
	got, err = TextRuns(out, 0)
	if err != nil || len(got) != 2 || got[1].Font != r.Font || got[1].Text != a.Text {
		t.Fatalf("extended encoding %v, %v", got, err)
	}
	a.Text = "漢"
	if _, err := ReplaceText(d, r, a); err == nil {
		t.Fatal("reused a code absent from the PDF font")
	}
}

func TestRangeAndOverlappingLines(t *testing.T) {
	a := annot.New(1, 0, annot.Text, geom.Point{X: 72, Y: 145}, annot.DefaultStyle)
	a.Text = "Second line"
	makePage := func() ([]byte, []TextRun) {
		d, err := Flatten(samplePDF(1), []annot.Annotation{a})
		if err != nil {
			t.Fatal(err)
		}
		runs, err := TextRuns(d, 0)
		if err != nil || len(runs) != 2 {
			t.Fatalf("runs %v, %v", runs, err)
		}
		return d, runs
	}
	_, runs := makePage()
	from, to := geom.Point{X: 72, Y: 80}, geom.Point{X: runs[1].Bounds.Max.X - 0.1, Y: 154}
	for _, sel := range []Selection{SelectRange(runs, from, to), SelectRange(runs, to, from)} {
		if sel.Text != "Page 1\nSecond line" || len(sel.Boxes) != 2 {
			t.Fatalf("selection %+v", sel)
		}
	}
	a.Points[0].Y = 73
	d, runs := makePage()
	draft, _ := runs[0].Draft(0)
	draft.Text = "Replacement"
	if _, err := ReplaceText(d, runs[0], draft); err == nil {
		t.Fatal("removed overlapping text")
	}
}

func TestBadPageIsAnError(t *testing.T) {
	if _, err := TextRuns(samplePDF(1), 100); err == nil {
		t.Fatal("accepted missing page")
	}
}
