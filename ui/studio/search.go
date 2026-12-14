package studio

import (
	"context"

	"gopdf/internal/pdf"
)

// reset clears results that refer to an older version of the document.
func (sp *searchPanel) reset() {
	if sp.cancel != nil {
		sp.cancel()
		sp.cancel = nil
	}
	sp.results, sp.query = nil, ""
	sp.gen++
	sp.running = false
}

// focus shows the panel and puts the caret in the field.
func (sp *searchPanel) focus() {
	sp.s.showTab(tabSearch)
	sp.field.Focus()
}

func (sp *searchPanel) run(query string) {
	sp.reset()
	if sp.s.renderer == nil || query == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	sp.cancel = cancel
	gen, r, n := sp.gen, sp.s.renderer, sp.s.pageCount()
	sp.query, sp.results, sp.running = query, nil, true
	go func() {
		defer cancel()
		var found []pdf.Match
		for p := 0; p < n && len(found) < maxMatches; p++ {
			if ctx.Err() != nil {
				return
			}
			text, err := r.Text(p)
			if err != nil {
				break // the renderer was replaced; a newer search will run
			}
			found = append(found, pdf.FindInText(p, text, query, maxMatches-len(found))...)
		}
		sp.s.win.Post(func() {
			if gen == sp.gen {
				sp.results, sp.running = found, false
			}
		})
	}()
}
