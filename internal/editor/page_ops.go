package editor

import (
	"gopdf/internal/annot"
	"gopdf/internal/pdf"
)

// US Letter, in points: the size of a blank page in an empty document.
const letterW, letterH = 612.0, 792.0

func reload(s Snapshot, data []byte, err error) (Snapshot, error) {
	if err != nil {
		return s, err
	}
	doc, err := pdf.Load(data)
	if err != nil {
		return s, err
	}
	s.Doc = doc
	return s, nil
}

// Rotate turns pages a quarter turn clockwise (cw) or counter-clockwise,
// turning their markup with them.
func Rotate(s Snapshot, pages []int, cw bool) (Snapshot, error) {
	if err := checkPages(s, pages...); err != nil {
		return s, err
	}
	deg := 90
	if !cw {
		deg = -90
	}
	data, err := pdf.Rotate(s.Doc.Data, pages, deg)
	next, err := reload(s, data, err)
	if err != nil {
		return s, err
	}
	next = next.withAnnots()
	for _, p := range pages {
		w, h := s.Doc.Pages[p].Size()
		annot.RotatePage(next.Annots, p, cw, w, h)
	}
	return next, nil
}

// InsertBlank adds an empty page, the size of page after, right after it.
func InsertBlank(s Snapshot, after int) (Snapshot, error) {
	w, h := letterW, letterH
	if after != -1 {
		if err := checkPages(s, after); err != nil {
			return s, err
		}
		w, h = s.Doc.Pages[after].Size()
	}
	data, err := pdf.InsertBlank(s.Doc.Data, after, w, h)
	next, err := reload(s, data, err)
	if err != nil {
		return s, err
	}
	next = next.withAnnots()
	for i := range next.Annots {
		if next.Annots[i].Page > after {
			next.Annots[i].Page++
		}
	}
	return next, nil
}

// Merge appends the pages of other documents.
func Merge(s Snapshot, others ...[]byte) (Snapshot, error) {
	data, err := pdf.Merge(s.Doc.Data, others...)
	return reload(s, data, err)
}

// Watermark stamps text on every page.
func Watermark(s Snapshot, wm pdf.Watermark) (Snapshot, error) {
	data, err := pdf.AddWatermark(s.Doc.Data, wm)
	return reload(s, data, err)
}

// PageNumbers stamps page numbers on every page.
func PageNumbers(s Snapshot, format string, pos pdf.PageNumberPosition, size int) (Snapshot, error) {
	data, err := pdf.AddPageNumbers(s.Doc.Data, format, pos, size)
	return reload(s, data, err)
}

// SetMetadata replaces the document information.
func SetMetadata(s Snapshot, m pdf.Metadata) (Snapshot, error) {
	data, err := pdf.SetMetadata(s.Doc.Data, m)
	return reload(s, data, err)
}

// ReplaceText returns a single undoable change, preserving pending markup.
func ReplaceText(s Snapshot, run pdf.TextRun, a annot.Annotation) (Snapshot, error) {
	data, err := pdf.ReplaceText(s.Doc.Data, run, a)
	return reload(s, data, err)
}
