package studio

import (
	"errors"

	"github.com/xmhrnx/giode/v2"

	"gopdf/internal/annot"
	"gopdf/internal/signature"
)

// show opens the dialog; then, when not nil, runs once the new signature
// is saved (to place it where the user clicked).
func (d *signatureDialog) show(then func()) {
	d.then, d.problem = then, ""
	d.signer.reset()
	d.pad.clear()
	d.typed.reset()
	d.open = true
	if d.mode.Selected() == modeType {
		d.typed.name.Focus()
	}
}

func (d *signatureDialog) submit() {
	sig, err := d.mark()
	if err != nil {
		d.problem = err.Error()
		return
	}
	d.save.Loading(true)
	d.signer.resolve(func(fingerprint string) {
		d.save.Loading(false)
		sig.DigitalID = fingerprint
		if fingerprint != "" {
			d.s.memory.prefs.DigitalID = fingerprint
		}
		d.finish(sig)
	}, func(err error) {
		d.save.Loading(false)
		d.problem = err.Error()
	})
}

// mark returns the drawn or typed signature.
func (d *signatureDialog) mark() (signature.Signature, error) {
	if d.mode.Selected() == modeType {
		sig, err := d.typed.signature()
		if err != nil {
			return sig, errors.New("type the name to sign with")
		}
		d.s.memory.prefs.SignatureFont = d.typed.fontName()
		return sig, nil
	}
	sig, ok := d.pad.signature()
	if !ok {
		return sig, errors.New("draw your signature in the box")
	}
	return sig, nil
}

// finish saves sig and places it, or picks the tool to place it with.
func (d *signatureDialog) finish(sig signature.Signature) {
	d.open = false
	d.s.signatures.add(d.s, sig)
	if d.then != nil {
		d.then()
		return
	}
	d.s.setTool(Tool(annot.Signature))
	d.s.toasts.Show(giode.ToastSuccess, "Signature saved. Click on a page to place it.")
}
