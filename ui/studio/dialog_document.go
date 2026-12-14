package studio

import (
	"unicode/utf8"

	"github.com/xmhrnx/giode/v2"

	"gopdf/internal/editor"
)

func (d *propertiesDialog) show() {
	m := d.s.doc.Doc().Meta
	d.title.SetText(m.Title)
	d.author.SetText(m.Author)
	d.subject.SetText(m.Subject)
	d.keywords.SetText(m.Keywords)
	d.open = true
}

func (d *propertiesDialog) submit() {
	d.open = false
	m := d.s.doc.Doc().Meta
	m.Title, m.Author, m.Subject, m.Keywords = d.title.Text(), d.author.Text(), d.subject.Text(), d.keywords.Text()
	d.s.runEdit("Updating properties", "Properties updated", func(snap editor.Snapshot) (editor.Snapshot, error) {
		return editor.SetMetadata(snap, m)
	})
}

func (d *securityDialog) show() {
	sec := d.s.doc.Security
	d.user.SetText(sec.UserPassword)
	d.confirm.SetText(sec.UserPassword)
	d.owner.SetText(sec.OwnerPassword)
	d.problem, d.open = "", true
	d.user.Focus()
}

func (d *securityDialog) submit() {
	switch {
	case utf8.RuneCountInString(d.user.Text()) < minPasswordLen:
		d.problem = "Use at least 4 characters."
	case d.user.Text() != d.confirm.Text():
		d.problem = "The passwords don't match."
	default:
		d.open = false
		d.setSecurity(editor.Security{UserPassword: d.user.Text(), OwnerPassword: d.owner.Text()})
		d.s.toasts.Show(giode.ToastSuccess, "The file will be encrypted when you save it")
	}
}

func (d *securityDialog) setSecurity(sec editor.Security) {
	d.s.doc.Security = sec
	d.s.doc.Touch()
}
