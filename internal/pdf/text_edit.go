package pdf

import (
	"errors"
	"strings"
	"unicode"

	"gopdf/internal/annot"
	"gopdf/internal/geom"
	"gopdf/internal/typeface"
)

// ReplaceText removes one run and writes its replacement as searchable page
// content. The original bytes stay untouched if a neighboring line intersects
// the removal area, the text layer is stale, or a font cannot be encoded.
func ReplaceText(data []byte, r TextRun, a annot.Annotation) ([]byte, error) {
	if !r.Horizontal || len(r.centers) == 0 || a.Kind != annot.Text {
		return nil, errors.New("select a horizontal text line")
	}
	runs, err := TextRuns(data, a.Page)
	if err != nil {
		return nil, err
	}
	index := -1
	for i, other := range runs {
		if r.Bounds == other.Bounds && r.Text == other.Text && r.Font == other.Font {
			index = i
			break
		}
	}
	if index < 0 {
		return nil, errors.New("text has changed, select it again")
	}
	// A narrow band through the body avoids neighboring ascenders/descenders.
	x0, x1 := r.centers[0], r.centers[len(r.centers)-1]
	area := geom.Rect{Min: geom.Point{X: x0 - .01*r.Size, Y: r.Baseline - .38*r.Size}, Max: geom.Point{X: x1 + .01*r.Size, Y: r.Baseline - .22*r.Size}}
	if area.Dx() <= 0 {
		return nil, errors.New("cannot edit this writing direction")
	}
	var original *textFont
	if a.Format.Family == r.Font+" (PDF)" && strings.TrimSpace(a.Text) != "" {
		k, _ := typeface.Match(r.Font)
		if k.Bold && !a.Format.Bold || k.Italic && !a.Format.Italic {
			return nil, errors.New("choose a regular font to remove the original style")
		}
		original = &textFont{name: r.Font, bold: a.Format.Bold && !k.Bold, italic: a.Format.Italic && !k.Italic}
	}
	clean, err := processText(data, a.Page, &area, original)
	if err != nil {
		return nil, err
	}
	remaining, err := TextRuns(clean, a.Page)
	if err != nil {
		return nil, err
	}
	if plainText(runs, index) != plainText(remaining, -1) {
		return nil, errors.New("cannot isolate this text without affecting other content")
	}
	if strings.TrimSpace(a.Text) == "" {
		return clean, nil
	}
	a = a.Clone()
	r.Align(&a)
	if original != nil {
		return writeOriginal(clean, a, *original)
	}
	return Flatten(clean, []annot.Annotation{a})
}

func plainText(runs []TextRun, skip int) string {
	var b strings.Builder
	for i, r := range runs {
		if i == skip {
			continue
		}
		for _, c := range r.Text {
			if !unicode.IsSpace(c) {
				b.WriteRune(c)
			}
		}
	}
	return b.String()
}
