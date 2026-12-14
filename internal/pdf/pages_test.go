package pdf

import (
	"strings"
	"testing"
)

func TestArrangeRotateInsert(t *testing.T) {
	data := samplePDF(3)
	out, err := Arrange(data, []int{2, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	d := mustLoad(t, out)
	if d.PageCount() != 3 {
		t.Fatalf("pages = %d", d.PageCount())
	}
	r := mustRenderer(t, out)
	txt, err := r.Text(0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(txt, "Page 3") {
		t.Fatalf("first page text %q", txt)
	}
	rot, err := Rotate(out, []int{1}, 90)
	if err != nil {
		t.Fatal(err)
	}
	if d := mustLoad(t, rot); d.Pages[1].Rotate != 90 {
		t.Fatalf("rotation = %d", d.Pages[1].Rotate)
	}
	ins, err := InsertBlank(rot, -1, 300, 400)
	if err != nil {
		t.Fatal(err)
	}
	d = mustLoad(t, ins)
	if w, h := d.Pages[0].Size(); d.PageCount() != 4 || w != 300 || h != 400 {
		t.Fatalf("after insert: %d pages, first %vx%v", d.PageCount(), w, h)
	}
}

func TestMergeWatermarkNumbers(t *testing.T) {
	out, err := Merge(samplePDF(2), samplePDF(1))
	if err != nil {
		t.Fatal(err)
	}
	if out, err = AddWatermark(out, Watermark{Text: "DRAFT", FontSize: 48, Rotation: 45, Opacity: 0.3, Color: "#ff0000"}); err != nil {
		t.Fatal(err)
	}
	if out, err = AddPageNumbers(out, "%p / %P", BottomCenter, 10); err != nil {
		t.Fatal(err)
	}
	if d := mustLoad(t, out); d.PageCount() != 3 {
		t.Fatalf("pages = %d", d.PageCount())
	}
}
