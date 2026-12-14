package studio

import (
	"context"
	"io"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"gopdf/internal/digitalid"
)

func (d *digitalIDsDialog) pickFile() {
	go func() {
		files, err := files.Pick(context.Background(), d.s.win, files.PickOptions{Types: []string{"p12", "pfx"}})
		if err != nil || len(files) == 0 {
			if err != nil {
				d.s.win.Post(func() { d.s.showError(err) })
			}
			return
		}
		data, err := io.ReadAll(files[0])
		files[0].Close()
		d.s.win.Post(func() {
			if err != nil {
				d.s.showError(err)
				return
			}
			d.file, d.fileName = data, files[0].Name
		})
	}()
}

func (d *digitalIDsDialog) submit() {
	if d.mode.Selected() == idModeCreate && d.pass.Text() != d.confirm.Text() {
		d.problem = "The passwords don't match."
		return
	}
	if d.mode.Selected() == idModeImport && d.file == nil {
		d.problem = "Choose the .p12 or .pfx file of your digital ID."
		return
	}
	id := digitalid.Identity{Name: d.name.Text(), Email: d.email.Text(), Organization: d.org.Text()}
	importing, file, pass := d.mode.Selected() == idModeImport, d.file, d.pass.Text()
	d.add.Loading(true)
	go func() {
		var (
			info digitalid.Info
			err  error
		)
		if importing {
			info, err = d.s.ids.store.Import(file, pass)
		} else {
			info, err = d.s.ids.store.Create(id, pass)
		}
		d.s.win.Post(func() {
			d.add.Loading(false)
			if err != nil {
				d.problem = err.Error()
				return
			}
			d.problem, d.file, d.fileName = "", nil, ""
			d.pass.SetText("")
			d.confirm.SetText("")
			d.s.ids.added(info)
			d.s.toasts.Show(giode.ToastSuccess, "Digital ID added for "+info.Identity.Name)
			if d.then != nil {
				d.open = false
				d.then(info)
			}
		})
	}()
}
