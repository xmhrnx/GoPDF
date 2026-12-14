package studio

import (
	"errors"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gopdf/internal/digitalid"
)

// reset lists the stored IDs, with the one used last selected, or the
// form for someone new when there are none.
func (p *signerPanel) reset() {
	opts := make([]string, 0, len(p.s.ids.list)+2)
	selected := 0
	for i, info := range p.s.ids.list {
		label := info.Identity.Name
		if info.Identity.Email != "" {
			label += " · " + info.Identity.Email
		}
		opts = append(opts, label)
		if info.Fingerprint == p.s.defaultDigitalID() {
			selected = i
		}
	}
	p.choice.SetOptions(append(opts, signerNew, signerNone)...)
	p.choice.SetSelected(selected)
	for _, f := range []*input.Input{p.name, p.email, p.org, p.pass, p.confirm} {
		f.SetText("")
	}
}

func (p *signerPanel) isNew() bool  { return p.choice.Value() == signerNew }
func (p *signerPanel) isNone() bool { return p.choice.Value() == signerNone }

// signerName is the name of the person signing, for a typed signature.
func (p *signerPanel) signerName() string {
	if i := p.choice.Selected(); i >= 0 && i < len(p.s.ids.list) {
		return p.s.ids.list[i].Identity.Name
	}
	if p.isNew() {
		return strings.TrimSpace(p.name.Text())
	}
	return ""
}

// resolve finds the digital ID chosen, creating it for someone new in the
// background, and hands its fingerprint ("" for none) to then, or the
// problem to fail.
func (p *signerPanel) resolve(then func(fingerprint string), fail func(error)) {
	switch i := p.choice.Selected(); {
	case i >= 0 && i < len(p.s.ids.list):
		then(p.s.ids.list[i].Fingerprint)
		return
	case p.isNone():
		then("")
		return
	}
	if p.pass.Text() != p.confirm.Text() {
		fail(errors.New("the passwords don't match"))
		return
	}
	id := digitalid.Identity{Name: p.name.Text(), Email: p.email.Text(), Organization: p.org.Text()}
	pass := p.pass.Text()
	go func() {
		info, err := p.s.ids.store.Create(id, pass)
		p.s.win.Post(func() {
			if err != nil {
				fail(err)
				return
			}
			p.s.ids.added(info)
			then(info.Fingerprint)
		})
	}()
}
