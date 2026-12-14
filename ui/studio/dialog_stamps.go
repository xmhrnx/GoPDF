package studio

import (
	"strings"

	"gopdf/internal/editor"
	"gopdf/internal/pdf"
)

func (d *pageNumbersDialog) submit() {
	d.open = false
	format := numberFormats[d.format.Selected()]
	pos := numberPositions[d.vertical.Selected()*3+d.align.Selected()]
	d.s.runEdit("Numbering pages", "Page numbers added", func(snap editor.Snapshot) (editor.Snapshot, error) {
		return editor.PageNumbers(snap, format, pos, 10)
	})
}

func (d *watermarkDialog) show() {
	d.open = true
	d.text.Focus()
}

func (d *watermarkDialog) submit() {
	text := strings.TrimSpace(d.text.Text())
	if text == "" {
		text = "CONFIDENTIAL"
	}
	d.open = false
	wm := pdf.Watermark{
		Text: text, FontSize: watermarkSizes[d.size.Selected()], Rotation: watermarkAngles[d.angle.Selected()],
		Opacity: watermarkOpacities[d.opacity.Selected()], Color: d.color.Hex(), OnTop: d.onTop.Checked(),
	}
	d.s.runEdit("Adding watermark", "Watermark added", func(snap editor.Snapshot) (editor.Snapshot, error) {
		return editor.Watermark(snap, wm)
	})
}
