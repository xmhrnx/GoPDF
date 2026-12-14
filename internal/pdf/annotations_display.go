package pdf

import (
	"context"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// displayCopy returns data with every annotation's normal appearance
// (signature fields, filled form fields, comments) drawn into its page's
// content, for renderers that only draw page content. It returns data
// itself when no page has an annotation to draw. The copy is for display
// only; it is never saved.
func displayCopy(data []byte) ([]byte, error) {
	ctx, err := readContext(data)
	if err != nil {
		return nil, err
	}
	drawn := false
	for n := 1; n <= ctx.PageCount; n++ {
		ok, err := drawAnnotations(ctx, n)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", n, err)
		}
		drawn = drawn || ok
	}
	if !drawn {
		return data, nil
	}
	return writeContext(ctx)
}

// drawAnnotations appends the appearances of page n's annotations to its
// content, reporting whether there were any.
func drawAnnotations(ctx *model.Context, n int) (bool, error) {
	pageDict, _, inh, err := ctx.PageDict(context.Background(), n, false)
	if err != nil {
		return false, err
	}
	annots, err := ctx.DereferenceArray(pageDict["Annots"])
	if err != nil || len(annots) == 0 {
		return false, err
	}
	res := copyDict(inh.Resources)
	xobjects, err := subDict(ctx, res, "XObject")
	if err != nil {
		return false, err
	}
	var cb contentBuilder
	for i, obj := range annots {
		form, m, ok := appearance(ctx, obj)
		if !ok {
			continue
		}
		name := fmt.Sprintf("GoPDFAnnot%d", i)
		xobjects[name] = form
		cb.op("q %s %s %s %s %s %s cm /%s Do Q", num(m[0]), num(m[1]), num(m[2]), num(m[3]), num(m[4]), num(m[5]), name)
	}
	if cb.b.Len() == 0 {
		return false, nil
	}
	pageDict["Resources"] = res
	return true, wrapContents(ctx, pageDict, cb.bytes())
}
