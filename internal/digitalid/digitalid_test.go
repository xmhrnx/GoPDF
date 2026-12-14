package digitalid

import (
	"errors"
	"os"
	"testing"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func TestCreateUnlockImportDelete(t *testing.T) {
	s := &Store{dir: t.TempDir()}
	info, err := s.Create(Identity{Name: "Jane Doe", Email: "jane@example.com", Organization: "Acme"}, "secret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !info.SelfSigned || info.Identity.Email != "jane@example.com" || info.Identity.Organization != "Acme" {
		t.Fatalf("info = %+v", info)
	}
	if _, err := s.Unlock(info.Fingerprint, "wrong"); !errors.Is(err, ErrPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	signer, err := s.Unlock(info.Fingerprint, "secret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if signer.Cert.Subject.CommonName != "Jane Doe" {
		t.Fatalf("cert subject = %v", signer.Cert.Subject)
	}
	file, err := os.ReadFile(s.file(info.Fingerprint))
	if err != nil {
		t.Fatal(err)
	}
	if imported, err := s.Import(file, "secret-pass"); err != nil || imported.Fingerprint != info.Fingerprint {
		t.Fatalf("reimport: %v, %v", imported, err)
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("list = %v", list)
	}
	if err := s.Delete(info.Fingerprint); err != nil {
		t.Fatal(err)
	}
	list, err = s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("after delete = %v", list)
	}
}

func TestCreateRejectsWeakInput(t *testing.T) {
	s := &Store{dir: t.TempDir()}
	if _, err := s.Create(Identity{Name: "Jane"}, "123"); !errors.Is(err, ErrShortPass) {
		t.Fatalf("short password: %v", err)
	}
	if _, err := s.Create(Identity{Name: "Jane"}, "密码短"); !errors.Is(err, ErrShortPass) {
		t.Fatalf("short Unicode password: %v", err)
	}
	if _, err := s.Create(Identity{Name: "  "}, "long-enough"); !errors.Is(err, ErrNoName) {
		t.Fatalf("no name: %v", err)
	}
}

func TestImportWithBrokenIndexPreservesPreviousKey(t *testing.T) {
	s := NewStoreAt(t.TempDir())
	info, err := s.Create(Identity{Name: "Jane"}, "original")
	if err != nil {
		t.Fatal(err)
	}
	signer, err := s.Unlock(info.Fingerprint, "original")
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := pkcs12.Modern.Encode(signer.Key, signer.Cert, nil, "updated")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.index(), []byte("["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Import(replacement, "updated"); err == nil {
		t.Fatal("import succeeded despite broken index")
	}
	if _, err := s.Unlock(info.Fingerprint, "original"); err != nil {
		t.Fatalf("previous key unavailable after failed import: %v", err)
	}
}

func TestUnavailableStore(t *testing.T) {
	var s *Store
	if _, err := s.Create(Identity{Name: "Jane"}, "secret"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.Import(nil, "secret"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("import: %v", err)
	}
	if _, err := s.Unlock("id", "secret"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := s.List(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("list: %v", err)
	}
	if err := s.Delete("id"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("delete: %v", err)
	}
}
