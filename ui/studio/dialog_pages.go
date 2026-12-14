package studio

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"gopdf/internal/editor"
)

func (d *splitDialog) show() {
	d.every.SetText("1")
	d.problem, d.open = "", true
	d.every.Focus()
}

func (d *splitDialog) submit() {
	n, err := strconv.Atoi(strings.TrimSpace(d.every.Text()))
	if err != nil || n < 1 {
		d.problem = "Enter a whole number of pages, 1 or more."
		return
	}
	d.open = false
	snap, base := d.s.doc.Snapshot(), baseName(d.s.doc.Name)
	var written int
	d.s.runBackground("Splitting", func() error {
		dir, err := files.PickFolder(context.Background(), d.s.win, files.FolderOptions{Title: "Where should the parts go?"})
		if err != nil {
			return err
		}
		parts, err := editor.Split(snap, n)
		if err != nil {
			return err
		}
		for i, part := range parts {
			name := filepath.Join(dir, fmt.Sprintf("%s-part-%d.pdf", base, i+1))
			if err := writeFileAtomic(name, part); err != nil {
				return err
			}
			written++
		}
		return nil
	}, func() { d.s.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Saved %d files", written)) })
}

func (d *extractDialog) show(pages string) {
	d.ranges.SetText(pages)
	d.problem, d.open = "", true
	d.ranges.Focus()
}

func (d *extractDialog) submit() {
	pages, err := editor.ParseRanges(d.ranges.Text(), d.s.pageCount())
	if err != nil {
		d.problem = err.Error()
		return
	}
	d.open = false
	snap := d.s.doc.Snapshot()
	name := fmt.Sprintf("%s-pages.pdf", baseName(d.s.doc.Name))
	d.s.exportFile("Extracting pages", name, func() ([]byte, error) { return editor.ExportPages(snap, pages) })
}
