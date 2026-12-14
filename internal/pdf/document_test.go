package pdf

import (
	"errors"
	"testing"
)

func TestEncryptOpen(t *testing.T) {
	out, err := Encrypt(samplePDF(1), "secret", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(out, ""); !errors.Is(err, ErrPassword) {
		t.Fatalf("open without password: %v", err)
	}
	if _, err := Open(out, "wrong"); !errors.Is(err, ErrPassword) {
		t.Fatalf("open with wrong password: %v", err)
	}
	d, err := Open(out, "secret")
	if err != nil {
		t.Fatal(err)
	}
	mustRenderer(t, d.Data)
}

func TestMetadata(t *testing.T) {
	out, err := SetMetadata(samplePDF(1), Metadata{Title: "Quarterly", Author: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if m := mustLoad(t, out).Meta; m.Title != "Quarterly" || m.Author != "Ada" {
		t.Fatalf("metadata = %+v", m)
	}
}

// A damaged file makes MuPDF throw, which on Windows exercises the
// setjmp/longjmp pair behind its fz_try/fz_catch.
func TestRendererRejectsDamagedFile(t *testing.T) {
	if r, err := NewRenderer([]byte("%PDF-1.7\n1 0 obj << /Type /Catalog >>\ngarbage")); err == nil {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
		t.Fatal("damaged file opened without error")
	}
}
