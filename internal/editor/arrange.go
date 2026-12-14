package editor

import (
	"errors"
	"fmt"
	"slices"

	"gopdf/internal/annot"
	"gopdf/internal/pdf"
)

// checkPages validates zero-based page indices before any slice access or
// PDF operation. An empty selection can mean all pages to the PDF library.
func checkPages(s Snapshot, pages ...int) error {
	if len(pages) == 0 {
		return errors.New("select at least one page")
	}
	n := s.Doc.PageCount()
	for _, page := range pages {
		if page < 0 || page >= n {
			return fmt.Errorf("page index %d is outside this %d-page document", page, n)
		}
	}
	return nil
}

// Arrange rebuilds the document from the pages in order (old indexes):
// leaving pages out deletes them, repeating one duplicates it. Markup
// follows its page.
func Arrange(s Snapshot, order []int) (Snapshot, error) {
	if err := checkPages(s, order...); err != nil {
		return s, err
	}
	data, err := pdf.Arrange(s.Doc.Data, order)
	next, err := reload(s, data, err)
	if err != nil {
		return s, err
	}
	next.Annots = remap(s.Annots, order)
	return next, nil
}

func remap(list []annot.Annotation, order []int) []annot.Annotation {
	var out []annot.Annotation
	used := map[int]bool{}
	for newPage, oldPage := range order {
		for _, a := range list {
			if a.Page != oldPage {
				continue
			}
			c := a.Clone()
			c.Page = newPage
			if used[oldPage] {
				c.ID = NewID()
			}
			out = append(out, c)
		}
		used[oldPage] = true
	}
	return out
}

// Delete removes pages; at least one page must remain.
func Delete(s Snapshot, pages []int) (Snapshot, error) {
	if err := checkPages(s, pages...); err != nil {
		return s, err
	}
	var order []int
	for i := range s.Doc.PageCount() {
		if !slices.Contains(pages, i) {
			order = append(order, i)
		}
	}
	return Arrange(s, order)
}

// Move puts page at index to.
func Move(s Snapshot, page, to int) (Snapshot, error) {
	if err := checkPages(s, page, to); err != nil {
		return s, err
	}
	order := make([]int, 0, s.Doc.PageCount())
	for i := range s.Doc.PageCount() {
		if i != page {
			order = append(order, i)
		}
	}
	order = slices.Insert(order, to, page)
	return Arrange(s, order)
}

// Duplicate inserts a copy of page right after it.
func Duplicate(s Snapshot, page int) (Snapshot, error) {
	if err := checkPages(s, page); err != nil {
		return s, err
	}
	order := make([]int, 0, s.Doc.PageCount()+1)
	for i := range s.Doc.PageCount() {
		order = append(order, i)
		if i == page {
			order = append(order, i)
		}
	}
	return Arrange(s, order)
}
