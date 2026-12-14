package pdf

import (
	"strings"
	"testing"

	"gopdf/internal/annot"
	"gopdf/internal/geom"
)

func TestFlattenRendersMarkup(t *testing.T) {
	data, err := Rotate(samplePDF(1), []int{0}, 90)
	if err != nil {
		t.Fatal(err)
	}
	box := annot.New(1, 0, annot.Rect, geom.Point{X: 20, Y: 20}, annot.Style{Color: annot.Color{R: 255}, Width: 4, Filled: true})
	box.Extend(geom.Point{X: 120, Y: 120})
	text := annot.New(2, 0, annot.Text, geom.Point{X: 200, Y: 200}, annot.DefaultStyle)
	text.Text = "Hello (world)\nsecond line é"
	hl := annot.New(3, 0, annot.Highlight, geom.Point{X: 300, Y: 300}, annot.Style{Color: annot.Swatches[3]})
	hl.Extend(geom.Point{X: 400, Y: 330})
	out, err := Flatten(data, []annot.Annotation{box, text, hl})
	if err != nil {
		t.Fatal(err)
	}
	r := mustRenderer(t, out)
	img, err := r.Render(0, 72)
	if err != nil {
		t.Fatal(err)
	}
	// The display-space point (70, 70) is inside the filled red box.
	c := img.RGBAAt(70, 70)
	if c.R < 200 || c.G > 60 || c.B > 60 {
		t.Fatalf("pixel at box center = %v, want red", c)
	}
	txt, err := r.Text(0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(txt, "Hello (world)") {
		t.Fatalf("flattened text missing: %q", txt)
	}
}

func TestFlattenSignature(t *testing.T) {
	strokes := [][]geom.Point{{{X: 0, Y: 0.5}, {X: 1, Y: 0.5}}}
	st := annot.DefaultStyleFor(annot.Signature)
	st.Width = 6
	sig := annot.NewSignature(1, 0, geom.Point{X: 300, Y: 400}, strokes, nil, 4, st)
	out, err := Flatten(samplePDF(1), []annot.Annotation{sig})
	if err != nil {
		t.Fatal(err)
	}
	r := mustRenderer(t, out)
	img, err := r.Render(0, 72)
	if err != nil {
		t.Fatal(err)
	}
	// The stroke crosses the box's middle: (300, 400) is inked.
	if c := img.RGBAAt(300, 400); c.R > 120 {
		t.Fatalf("pixel on the signature = %v, want dark ink", c)
	}
}

func TestFlattenTypedSignature(t *testing.T) {
	// A square ring: outer square, inner square, filled non-zero with
	// opposite windings, so the middle stays empty.
	fills := [][]geom.Point{
		{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}},
		{{X: 0.3, Y: 0.3}, {X: 0.3, Y: 0.7}, {X: 0.7, Y: 0.7}, {X: 0.7, Y: 0.3}},
	}
	st := annot.DefaultStyleFor(annot.Signature)
	st.Size = 100
	sig := annot.NewSignature(1, 0, geom.Point{X: 300, Y: 400}, nil, fills, 1, st)
	out, err := Flatten(samplePDF(1), []annot.Annotation{sig})
	if err != nil {
		t.Fatal(err)
	}
	r := mustRenderer(t, out)
	img, err := r.Render(0, 72)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(260, 360); c.R > 120 {
		t.Fatalf("ring pixel = %v, want ink", c)
	}
	if c := img.RGBAAt(300, 400); c.R < 200 {
		t.Fatalf("hole pixel = %v, want paper", c)
	}
}
