package studio

import (
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gopdf/internal/annot"
	"gopdf/internal/digitalid"
	"gopdf/internal/pdf"
)

// show opens the dialog on fields.
func (d *signatureDetailsDialog) show(fields []pdf.SignatureField) {
	d.fields, d.pending, d.open = fields, nil, true
	d.list.ScrollTo(0)
}

// showAll opens the dialog on every signature of the document: those in
// the file and those that saving will add.
func (d *signatureDetailsDialog) showAll() {
	d.show(d.s.doc.Doc().Signatures)
	for _, a := range d.s.doc.Annots() {
		if a.Kind == annot.Signature && a.Seal != nil {
			d.pending = append(d.pending, a)
		}
	}
}

// show opens the manager; then, when not nil, receives the next ID added.
func (d *digitalIDsDialog) show(then func(digitalid.Info)) {
	d.then, d.problem, d.open = then, "", true
	d.mode.SetSelected(idModeCreate)
	for _, f := range []*input.Input{d.pass, d.confirm} {
		f.SetText("")
	}
	if len(d.s.ids.list) == 0 {
		d.name.Focus()
	}
}

// ask shows the dialog for info; then runs once the ID is unlocked.
func (d *unlockIDDialog) ask(info digitalid.Info, then func()) {
	d.info, d.then, d.problem, d.open = info, then, "", true
	d.field.SetText("")
	d.field.Focus()
}

func (d *unlockIDDialog) submit() {
	fp, pw := d.info.Fingerprint, d.field.Text()
	d.ok.Loading(true)
	go func() {
		signer, err := d.s.ids.store.Unlock(fp, pw)
		d.s.win.Post(func() {
			d.ok.Loading(false)
			if err != nil {
				d.problem = err.Error()
				d.field.SelectAll()
				return
			}
			d.s.ids.unlocked[fp] = signer
			d.open = false
			d.then()
		})
	}()
}
