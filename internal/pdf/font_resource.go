package pdf

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/encoding/charmap"

	"gopdf/internal/annot"
	"gopdf/internal/typeface"
)

type textFont struct {
	name         string
	ref          types.IndirectRef
	codes        map[rune]uint16
	short        bool
	bold, italic bool // synthetic styles for families missing the requested face
}

func (f textFont) encode(line string) string {
	if f.codes == nil {
		return pdfString(line)
	}
	var out strings.Builder
	out.WriteByte('<')
	for _, r := range line {
		if f.short {
			fmt.Fprintf(&out, "%02X", f.codes[r])
		} else {
			fmt.Fprintf(&out, "%04X", f.codes[r])
		}
	}
	out.WriteByte('>')
	return out.String()
}

// Build one resource per face across all pages. Give each distinct rune a
// CID, including characters that share the same glyph but copy differently.
func prepareFonts(ctx *model.Context, list []annot.Annotation) (map[typeface.Format]textFont, error) {
	texts := map[typeface.Format]*strings.Builder{}
	for _, a := range list {
		if a.Kind != annot.Text {
			continue
		}
		for _, span := range a.TextSpans() {
			k := fontKey(a, span)
			if texts[k] == nil {
				texts[k] = new(strings.Builder)
			}
			texts[k].WriteString(span.Text)
		}
	}
	fonts := map[typeface.Format]textFont{}
	for k, b := range texts {
		f, err := makeFont(ctx, k, strings.ReplaceAll(b.String(), "\n", ""))
		if err != nil {
			return nil, err
		}
		fonts[k] = f
	}
	return fonts, nil
}

func fontKey(a annot.Annotation, span annot.TextSpan) typeface.Format {
	k := span.Style.Format(a.Format.Family)
	k.Strike, k.Underline = false, false
	return k
}

func makeFont(ctx *model.Context, k typeface.Format, text string) (textFont, error) {
	var f textFont
	if name := k.Standard(); name != "" {
		if _, err := charmap.Windows1252.NewEncoder().String(text); err == nil {
			ref, err := ctx.IndRefForNewObject(types.Dict{"Type": types.Name("Font"), "Subtype": types.Name("Type1"), "BaseFont": types.Name(name), "Encoding": types.Name("WinAnsiEncoding")})
			if err == nil {
				f.ref = *ref
			}
			return f, err
		}
		// Use an embedded Unicode face for text outside the standard encoding.
		k.Family = "Go"
	}
	face := k.Resolve()
	if face == nil {
		return f, fmt.Errorf("import %s or select another font", k.Name())
	}
	return embedFont(ctx, k, text, face, nil)
}

func embedFont(ctx *model.Context, k typeface.Format, text string, face *typeface.Face, desc *types.IndirectRef) (textFont, error) {
	var f textFont
	f.bold = k.Bold && !face.Bold
	f.italic = k.Italic && !face.Italic
	f.codes = map[rune]uint16{}
	glyphs := []byte{0, 0}
	widths := types.Array{}
	var chars []rune
	for _, r := range text {
		if f.codes[r] != 0 {
			continue
		}
		if len(chars) >= 65535 {
			return f, fmt.Errorf("too many distinct characters for %s", face.Family)
		}
		id, width, err := face.Glyph(r)
		if err != nil {
			return f, err
		}
		chars = append(chars, r)
		f.codes[r] = uint16(len(chars))
		glyphs = binary.BigEndian.AppendUint16(glyphs, uint16(id))
		widths = append(widths, types.Integer(width))
	}
	if desc == nil {
		var err error
		desc, err = descriptor(ctx, face)
		if err != nil {
			return f, err
		}
	}
	gids, err := ctx.StreamDictIndRef(glyphs)
	if err != nil {
		return f, err
	}
	cmap, err := ctx.StreamDictIndRef(toUnicode(chars))
	if err != nil {
		return f, err
	}
	name := types.Name(face.PostScript)
	cid, err := ctx.IndRefForNewObject(types.Dict{
		"Type": types.Name("Font"), "Subtype": types.Name("CIDFontType2"), "BaseFont": name,
		"CIDSystemInfo":  types.Dict{"Registry": types.StringLiteral("Adobe"), "Ordering": types.StringLiteral("Identity"), "Supplement": types.Integer(0)},
		"FontDescriptor": *desc, "CIDToGIDMap": *gids, "W": types.Array{types.Integer(1), widths},
	})
	if err != nil {
		return f, err
	}
	ref, err := ctx.IndRefForNewObject(types.Dict{"Type": types.Name("Font"), "Subtype": types.Name("Type0"), "BaseFont": name,
		"Encoding": types.Name("Identity-H"), "DescendantFonts": types.Array{*cid}, "ToUnicode": *cmap})
	if err == nil {
		f.ref = *ref
	}
	return f, err
}

func descriptor(ctx *model.Context, face *typeface.Face) (*types.IndirectRef, error) {
	sd, err := ctx.NewStreamDictForBuf(face.Data)
	if err != nil {
		return nil, err
	}
	sd.Dict["Length1"] = types.Integer(len(face.Data))
	if err = sd.Encode(); err != nil {
		return nil, err
	}
	file, err := ctx.IndRefForNewObject(*sd)
	if err != nil {
		return nil, err
	}
	b, err := face.Font.Bounds(nil, fixed.I(1000), font.HintingNone)
	if err != nil {
		return nil, err
	}
	m, err := face.Font.Metrics(nil, fixed.I(1000), font.HintingNone)
	if err != nil {
		return nil, err
	}
	flags, angle := 32, 0
	if face.Italic {
		flags |= 64
		angle = -12
	}
	return ctx.IndRefForNewObject(types.Dict{
		"Type": types.Name("FontDescriptor"), "FontName": types.Name(face.PostScript), "Flags": types.Integer(flags), "ItalicAngle": types.Integer(angle),
		"Ascent": types.Integer(m.Ascent.Round()), "Descent": types.Integer(-m.Descent.Round()), "CapHeight": types.Integer(m.CapHeight.Round()),
		"FontBBox": types.NewIntegerArray(b.Min.X.Floor(), -b.Max.Y.Ceil(), b.Max.X.Ceil(), -b.Min.Y.Floor()), "StemV": types.Integer(80), "FontFile2": *file,
	})
}

func toUnicode(chars []rune) []byte {
	var cb contentBuilder
	cb.op("/CIDInit /ProcSet findresource begin 12 dict begin begincmap")
	cb.op("/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def")
	cb.op("/CMapName /GoPDF-UCS def /CMapType 2 def")
	cb.op("1 begincodespacerange <0000> <FFFF> endcodespacerange")
	for start := 0; start < len(chars); start += 100 {
		end := min(start+100, len(chars))
		cb.op("%d beginbfchar", end-start)
		for i := start; i < end; i++ {
			var units strings.Builder
			for _, u := range utf16.Encode([]rune{chars[i]}) {
				fmt.Fprintf(&units, "%04X", u)
			}
			cb.op("<%04X> <%s>", i+1, units.String())
		}
		cb.op("endbfchar")
	}
	cb.op("endcmap CMapName currentdict /CMap defineresource pop end end")
	return cb.bytes()
}
