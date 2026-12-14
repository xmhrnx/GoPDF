package pdf

import (
	"strings"
	"testing"
)

func TestFindInText(t *testing.T) {
	m := FindInText(4, "Alpha beta\ngamma BETA delta", "beta", 10)
	if len(m) != 2 || m[0].Page != 4 || !strings.Contains(m[1].Snippet, "gamma BETA") {
		t.Fatalf("matches = %+v", m)
	}
}

func TestFindInTextUnicodeOffsets(t *testing.T) {
	// Lowercasing can grow (Ⱥ -> ⱥ) or shrink (İ -> i) a UTF-8 sequence.
	for _, prefix := range []string{"Ⱥ", "İ"} {
		text := strings.Repeat(prefix, snippetRadius+1) + "MATCH " + strings.Repeat(prefix, snippetRadius+1) + "match"
		m := FindInText(0, text, "match", 2)
		if len(m) != 2 || !strings.Contains(m[0].Snippet, "MATCH") || !strings.HasSuffix(m[1].Snippet, "match") {
			t.Fatalf("prefix %q: matches = %+v", prefix, m)
		}
	}
}
