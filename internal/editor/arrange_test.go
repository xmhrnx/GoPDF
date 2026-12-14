package editor

import "testing"

func TestInvalidPageEdits(t *testing.T) {
	s := newTestSession(t, 2).Snapshot()
	for name, edit := range map[string]func() (Snapshot, error){
		"rotate missing page":    func() (Snapshot, error) { return Rotate(s, []int{2}, true) },
		"empty rotation":         func() (Snapshot, error) { return Rotate(s, nil, true) },
		"move before start":      func() (Snapshot, error) { return Move(s, 0, -1) },
		"move past end":          func() (Snapshot, error) { return Move(s, 0, 2) },
		"delete all":             func() (Snapshot, error) { return Delete(s, []int{0, 1}) },
		"duplicate missing page": func() (Snapshot, error) { return Duplicate(s, -1) },
		"insert beyond end":      func() (Snapshot, error) { return InsertBlank(s, 2) },
	} {
		t.Run(name, func(t *testing.T) {
			got, err := edit()
			if err == nil || got.Doc != s.Doc {
				t.Fatalf("expected unchanged document and an error, got %v", err)
			}
		})
	}
}

func TestSplitRejectsInvalidSize(t *testing.T) {
	s := newTestSession(t, 2).Snapshot()
	for _, every := range []int{-1, 0} {
		if _, err := Split(s, every); err == nil {
			t.Errorf("accepted split size %d", every)
		}
	}
}
