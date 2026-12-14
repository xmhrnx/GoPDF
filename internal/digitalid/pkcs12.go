package digitalid

import (
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"time"
	"unicode/utf8"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

// Errors reported to the user.
var (
	ErrPassword  = errors.New("the password is wrong")
	ErrShortPass = errors.New("use a password of at least 6 characters")
	ErrNotRSA    = errors.New("this digital ID's key type isn't supported; use an RSA ID")
)

// minPassword is the shortest password a new ID accepts.
const minPassword = 6

// Signer is an unlocked ID: what signing needs.
type Signer struct {
	Info  Info
	Key   crypto.Signer
	Cert  *x509.Certificate
	Chain []*x509.Certificate // issuers, nearest first; empty for self-signed
}

// Create makes a self-signed ID for id, protected by password.
func (s *Store) Create(id Identity, password string) (Info, error) {
	if s == nil {
		return Info{}, ErrUnavailable
	}
	if utf8.RuneCountInString(password) < minPassword {
		return Info{}, ErrShortPass
	}
	u, err := newSelfSigned(id, time.Now())
	if err != nil {
		return Info{}, err
	}
	p12, err := pkcs12.Modern.Encode(u.key, u.cert, nil, password)
	if err != nil {
		return Info{}, err
	}
	return s.add(p12, u.cert)
}

// Import stores a PKCS#12 (.p12, .pfx) ID, after checking password
// opens it.
func (s *Store) Import(p12 []byte, password string) (Info, error) {
	if s == nil {
		return Info{}, ErrUnavailable
	}
	u, err := decode(p12, password)
	if err != nil {
		return Info{}, err
	}
	return s.add(p12, u.Cert)
}

// Unlock opens the ID with fingerprint for signing.
func (s *Store) Unlock(fingerprint, password string) (*Signer, error) {
	if s == nil {
		return nil, ErrUnavailable
	}
	p12, err := os.ReadFile(s.file(fingerprint))
	if err != nil {
		return nil, err
	}
	return decode(p12, password)
}

func decode(p12 []byte, password string) (*Signer, error) {
	key, cert, chain, err := pkcs12.DecodeChain(p12, password)
	if errors.Is(err, pkcs12.ErrIncorrectPassword) {
		return nil, ErrPassword
	}
	if err != nil {
		return nil, fmt.Errorf("can't read the digital ID: %w", err)
	}
	signer, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, ErrNotRSA
	}
	return &Signer{Info: infoOf(cert), Key: signer, Cert: cert, Chain: chain}, nil
}
