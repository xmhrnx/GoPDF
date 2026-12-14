package studio

// ask shows the question; then runs when action is chosen.
func (d *confirmDialog) ask(icon, title, message, action string, then func()) {
	d.icon, d.title, d.message, d.then, d.open = icon, title, message, then, true
	d.ok.Label(action)
}

// ask shows the dialog for p; wrong says the last attempt failed.
func (d *passwordDialog) ask(p pendingOpen, wrong bool) {
	d.pending, d.wrong, d.open = p, wrong, true
	d.field.SetText("")
	d.field.Focus()
}

func (d *passwordDialog) submit() {
	d.open = false
	next := d.pending
	next.password = d.field.Text()
	d.pending = pendingOpen{}
	d.field.SetText("")
	d.s.pending = append([]pendingOpen{next}, d.s.pending...)
	d.s.openNext()
}

func (d *passwordDialog) dismiss() {
	d.open = false
	d.pending = pendingOpen{}
	d.field.SetText("")
	d.s.openNext()
}

// ask shows the dialog for the document name; then runs once the
// changes are saved or discarded.
func (d *unsavedDialog) ask(name string, then func()) {
	d.name, d.then, d.open = name, then, true
}
