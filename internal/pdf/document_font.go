package pdf

import (
	"context"
	"fmt"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/text/encoding/charmap"

	"gopdf/internal/annot"
	"gopdf/internal/typeface"
)

// writeOriginal uses the document's encoding and existing font program. Never
// guess a code when the embedded subset lacks one of the replacement glyphs.
func writeOriginal(data []byte, a annot.Annotation, f textFont) ([]byte, error) {
	ctx, err := readContext(data)
	if err != nil {
		return nil, err
	}
	for _, r := range a.Text {
		_, ok := f.codes[r]
		if r == '\n' {
			continue
		}
		if f.codes == nil {
			_, ok = charmap.Windows1252.EncodeRune(r)
		}
		if !ok {
			face, desc := documentFace(ctx, a.Page, f.name)
			if face == nil {
				return nil, fmt.Errorf("the PDF font lacks %q, import the full font or choose another", r)
			}
			f, err = embedFont(ctx, a.Format, strings.ReplaceAll(a.Text, "\n", ""), face, desc)
			if err != nil {
				return nil, err
			}
			break
		}
	}

	resources := map[typeface.Format]textFont{}
	base, _ := typeface.Match(strings.TrimSuffix(a.Format.Family, " (PDF)"))
	for _, span := range a.TextSpans() {
		k := fontKey(a, span)
		if base.Bold && !k.Bold || base.Italic && !k.Italic {
			return nil, fmt.Errorf("choose a regular font to remove the original style")
		}
		variant := f
		variant.bold = k.Bold && !base.Bold
		variant.italic = k.Italic && !base.Italic
		resources[k] = variant
	}
	if err = flattenPage(ctx, a.Page+1, []annot.Annotation{a}, resources); err != nil {
		return nil, err
	}
	return writeContext(ctx)
}

// A ToUnicode map may only cover the characters used on the page even when
// the PDF carries a complete TrueType font. Reuse its descriptor and make
// another encoding for those additional glyphs, scoped to this document.
func documentFace(ctx *model.Context, page int, key string) (*typeface.Face, *types.IndirectRef) {
	_, _, inh, err := ctx.PageDict(context.Background(), page+1, false)
	if err != nil {
		return nil, nil
	}
	fonts, err := ctx.DereferenceDict(inh.Resources["Font"])
	if err != nil {
		return nil, nil
	}
	font, err := ctx.DereferenceDict(fonts[key])
	if err != nil {
		return nil, nil
	}
	if obj := font["DescendantFonts"]; obj != nil {
		children, err := ctx.DereferenceArray(obj)
		if err != nil || len(children) != 1 {
			return nil, nil
		}
		font, err = ctx.DereferenceDict(children[0])
		if err != nil {
			return nil, nil
		}
	}
	ref, ok := font["FontDescriptor"].(types.IndirectRef)
	if !ok {
		return nil, nil
	}
	desc, err := ctx.DereferenceDict(ref)
	if err != nil {
		return nil, nil
	}
	stream, _, err := ctx.DereferenceStreamDict(desc["FontFile2"])
	if err != nil || stream == nil || stream.DecodeWithLimit(32<<20) != nil {
		return nil, nil
	}
	face, err := typeface.Parse(stream.Content)
	if err != nil {
		return nil, nil
	}
	return face, &ref
}
