package pdf

import (
	"strings"
	"unicode/utf8"
)

// snippetRadius is how many runes of context surround a match.
const snippetRadius = 36

// Match is one hit of a text search.
type Match struct {
	Page    int
	Snippet string
}

// FindInText returns up to limit matches of query (case-insensitive) in
// text, with surrounding context collapsed onto one line.
func FindInText(page int, text, query string, limit int) []Match {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	// Lowercasing preserves rune counts, but a rune may change byte width.
	// Translate offsets into the original text only on pages with hits.
	lower := strings.ToLower(text)
	width := utf8.RuneCountInString(q)
	var original []rune
	var out []Match
	at := 0
	for len(out) < limit {
		before, after, found := strings.Cut(lower, q)
		if !found {
			break
		}
		if original == nil {
			original = []rune(text)
		}
		at += utf8.RuneCountInString(before)
		out = append(out, Match{Page: page, Snippet: snippet(original, at, width)})
		at += width
		lower = after
	}
	return out
}

func snippet(text []rune, at, n int) string {
	start := max(0, at-snippetRadius)
	end := min(len(text), at+n+snippetRadius)
	s := strings.Join(strings.Fields(string(text[start:end])), " ")
	if start > 0 {
		s = "…" + s
	}
	if end < len(text) {
		s += "…"
	}
	return s
}
