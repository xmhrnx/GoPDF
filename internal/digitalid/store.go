package digitalid

import (
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// ErrUnavailable reports that the user configuration folder could not be located.
var ErrUnavailable = errors.New("digital ID storage is unavailable")

// Store keeps IDs as PKCS#12 files in a folder, with an index of their
// public details.
type Store struct {
	dir string
}

// NewStore returns the store in the configuration folder of app.
func NewStore(app string) (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return &Store{dir: filepath.Join(dir, app, "digital-ids")}, nil
}

// List returns the stored IDs.
func (s *Store) List() ([]Info, error) {
	if s == nil {
		return nil, ErrUnavailable
	}
	b, err := os.ReadFile(s.index())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Info
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("read digital ID index: %w", err)
	}
	return list, nil
}

// Delete removes the ID with fingerprint.
func (s *Store) Delete(fingerprint string) error {
	list, err := s.List()
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(i Info) bool { return i.Fingerprint == fingerprint })
	if err := os.Remove(s.file(fingerprint)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return s.writeIndex(list)
}

func (s *Store) add(p12 []byte, cert *x509.Certificate) (Info, error) {
	// Read the index before replacing an existing password-protected key.
	list, err := s.List()
	if err != nil {
		return Info{}, err
	}
	info := infoOf(cert)
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return Info{}, err
	}
	if err := writePrivateFile(s.file(info.Fingerprint), p12); err != nil {
		return Info{}, err
	}
	// Re-importing a key can change its password, but all indexed
	// details are derived from its certificate and remain the same.
	if slices.ContainsFunc(list, func(i Info) bool { return i.Fingerprint == info.Fingerprint }) {
		return info, nil
	}
	if err := s.writeIndex(append(list, info)); err != nil {
		return Info{}, fmt.Errorf("write digital ID index: %w", err)
	}
	return info, nil
}

func (s *Store) writeIndex(list []Info) error {
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return writePrivateFile(s.index(), b)
}

func (s *Store) index() string { return filepath.Join(s.dir, "index.json") }

func (s *Store) file(fingerprint string) string {
	return filepath.Join(s.dir, filepath.Base(fingerprint)+".p12")
}

// NewStoreAt returns a store in dir.
func NewStoreAt(dir string) *Store { return &Store{dir: dir} }

// writePrivateFile replaces a key or index only after a successful write and
// close. CreateTemp uses mode 0600 and the same directory as the target.
func writePrivateFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".digital-id-*")
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	if err = errors.Join(writeErr, f.Close()); err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}
	return nil
}
