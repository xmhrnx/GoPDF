package pdf

import (
	"encoding/xml"
	"math"
	"strconv"
	"strings"

	"gopdf/internal/annot"
	"gopdf/internal/geom"
)

// TextRun is a single line fragment with a common size and family in page space.
type TextRun struct {
	Text, Font     string
	Size, Baseline float64
	Color          annot.Color
	Bounds         geom.Rect
	Horizontal     bool
	centers        []float64
	spans          []annot.TextSpan
	bold           bool
}

type xmlFont struct {
	Name  string  `xml:"name,attr"`
	Size  float64 `xml:"size,attr"`
	Chars []struct {
		Text  string  `xml:"c,attr"`
		Quad  string  `xml:"quad,attr"`
		Y     float64 `xml:"y,attr"`
		Color string  `xml:"color,attr"`
		Flags int     `xml:"flags,attr"`
	} `xml:"char"`
}

func TextRuns(data []byte, page int) ([]TextRun, error) {
	raw, err := processText(data, page, nil, nil)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Lines []struct {
			Dir   string    `xml:"dir,attr"`
			Fonts []xmlFont `xml:"font"`
		} `xml:"block>line"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	var result []TextRun
	for _, line := range doc.Lines {
		var runs []TextRun
		for _, f := range line.Fonts {
			var run *TextRun
			var text strings.Builder
			for _, c := range f.Chars {
				q := strings.Fields(c.Quad)
				if len(q) != 8 || f.Size <= 0 {
					continue
				}
				var bounds geom.Rect
				for j := 0; j < 8; j += 2 {
					x, _ := strconv.ParseFloat(q[j], 64)
					y, _ := strconv.ParseFloat(q[j+1], 64)
					p := geom.Point{X: x, Y: y}
					if j == 0 {
						bounds = geom.Rect{Min: p, Max: p}
					} else {
						bounds = bounds.Union(geom.Rect{Min: p, Max: p})
					}
				}
				color, _ := annot.ParseHex(c.Color)
				// MuPDF flags synthetic bold as bold or fill plus stroke.
				bold := c.Flags&8 != 0 || c.Flags&48 == 48
				if run == nil || run.bold != bold || run.Color != color || run.Horizontal && (math.Abs(run.Baseline-c.Y) > .1*f.Size || bounds.Min.X-run.Bounds.Max.X > f.Size) {
					if run != nil {
						run.Text = text.String()
						text.Reset()
					}
					runs = append(runs, TextRun{bold: bold, Font: f.Name, Size: f.Size, Baseline: c.Y, Color: color, Bounds: bounds, Horizontal: line.Dir == "1 0"})
					run = &runs[len(runs)-1]
				}
				run.Bounds = run.Bounds.Union(bounds)
				text.WriteString(c.Text)
				for range c.Text {
					run.centers = append(run.centers, (bounds.Min.X+bounds.Max.X)/2)
				}
			}
			if run != nil {
				run.Text = text.String()
			}
		}
		result = append(result, joinLine(runs)...)
	}
	return result, nil
}

func HitText(runs []TextRun, p geom.Point) *TextRun {
	var hit *TextRun
	best := math.Inf(1)
	for i, r := range runs {
		if !r.Bounds.Contains(p) || strings.TrimSpace(r.Text) == "" {
			continue
		}
		if d := math.Abs(r.Baseline - .35*r.Size - p.Y); d < best {
			hit = &runs[i]
			best = d
		}
	}
	return hit
}

func (r TextRun) Caret(x float64) int {
	for i, mid := range r.centers {
		if x < mid {
			return i
		}
	}
	return len(r.centers)
}

func (r TextRun) Draft(page int) (annot.Annotation, bool) {
	format, matched := r.format()
	a := annot.New(0, page, annot.Text, geom.Point{X: r.Bounds.Min.X}, annot.Style{Format: format, Color: r.Color, FontSize: r.Size})
	a.Text = r.Text
	if len(r.spans) > 0 {
		a.SetTextSpans(r.spans)
	}
	r.Align(&a)
	return a, matched
}

func (r TextRun) Align(a *annot.Annotation) {
	a.Points[0].Y = r.Baseline - a.FontSize*helvAscent - (a.LineHeight()-a.FontSize)/2
}
