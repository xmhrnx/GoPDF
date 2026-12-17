// Package typeface shares immutable font faces between preview and PDF export.
package typeface

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/pdfcpu/pdfcpu/pkg/font"
	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/encoding/charmap"
)

type Format struct {
	Family                          string
	Bold, Italic, Underline, Strike bool
}

func (f Format) Name() string {
	if f.Family == "" {
		return "Helvetica"
	}
	return f.Family
}

func (f Format) Standard() string {
	name := f.Name()
	if name != "Times" && name != "Courier" && name != "Helvetica" {
		return ""
	}
	style := ""
	if f.Bold {
		style = "Bold"
	}
	if f.Italic {
		if name == "Times" {
			style += "Italic"
		} else {
			style += "Oblique"
		}
	}
	if style != "" {
		return name + "-" + style
	}
	if name == "Times" {
		return "Times-Roman"
	}
	return name
}

type Face struct {
	Format
	PostScript string
	Data       []byte
	Font       *sfnt.Font
}

var (
	mu    sync.RWMutex
	faces = map[Format]*Face{}
)

func Register(face *Face) {
	mu.Lock()
	defer mu.Unlock()
	faces[face.Format] = face
}

func Families() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := []string{"Helvetica", "Times", "Courier"}
	for f := range faces {
		names = append(names, f.Family)
	}
	slices.Sort(names[3:])
	return slices.Compact(names)
}

// Resolve prefers a real variant, then the closest available file.
func (f Format) Resolve() *Face {
	mu.RLock()
	defer mu.RUnlock()
	f.Strike, f.Underline = false, false
	for _, d := range []Format{{}, {Italic: true}, {Bold: true}, {Bold: true, Italic: true}} {
		k := f
		k.Bold, k.Italic = k.Bold != d.Bold, k.Italic != d.Italic
		if face := faces[k]; face != nil {
			return face
		}
	}
	return nil
}

func normalized(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

// Match removes PDF subset prefixes and recognizes PostScript style suffixes.
func Match(name string) (Format, bool) {
	if i := strings.IndexByte(name, '+'); i == 6 {
		name = name[7:]
	}
	key := normalized(name)
	mu.RLock()
	defer mu.RUnlock()
	for k, face := range faces {
		if normalized(face.PostScript) == key {
			return k, true
		}
	}
	f := Format{Bold: strings.Contains(key, "bold"), Italic: strings.Contains(key, "italic") || strings.Contains(key, "oblique")}
	for _, suffix := range []string{"mt", "italic", "oblique", "bold", "regular", "roman"} {
		key = strings.TrimSuffix(key, suffix)
	}
	for k := range faces {
		if normalized(k.Family) == key {
			f.Family = k.Family
			return f, true
		}
	}
	switch key {
	case "helvetica", "nimbussans":
		return f, true
	case "times", "timesnew", "nimbus":
		f.Family = "Times"
		return f, true
	case "courier", "nimbusmono", "nimbusmonops":
		f.Family = "Courier"
		return f, true
	}
	if strings.Contains(key, "mono") || strings.Contains(key, "courier") {
		f.Family = "Courier"
	} else if strings.Contains(key, "times") || strings.Contains(key, "serif") && !strings.Contains(key, "sans") {
		f.Family = "Times"
	}
	return f, false
}

func (face *Face) Glyph(r rune) (sfnt.GlyphIndex, int, error) {
	id, err := face.Font.GlyphIndex(nil, r)
	if err != nil || id == 0 {
		return 0, 0, fmt.Errorf("%s has no glyph for %q", face.Family, r)
	}
	w, err := face.Font.GlyphAdvance(nil, id, fixed.I(1000), xfont.HintingNone)
	return id, w.Round(), err
}

func (f Format) Width(line string, size float64) float64 {
	if name := f.Standard(); name != "" {
		// pdfcpu measures core fonts by single-byte WinAnsi codes.
		if encoded, err := charmap.Windows1252.NewEncoder().String(line); err == nil {
			if w, err := font.TextWidthFloat(context.Background(), encoded, name, size); err == nil {
				return w
			}
		} else {
			f.Family = "Go"
		}
	}
	face := f.Resolve()
	width := 0
	for _, r := range line {
		if face != nil {
			if _, w, err := face.Glyph(r); err == nil {
				width += w
				continue
			}
		}
		width += 520
	}
	return float64(width) * size / 1000
}
