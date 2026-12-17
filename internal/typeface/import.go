package typeface

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font/sfnt"
)

const maxBytes = 32 << 20

func Parse(data []byte) (*Face, error) {
	if len(data) > maxBytes {
		return nil, errors.New("font exceeds 32 MiB")
	}
	if len(data) < 12 || string(data[:4]) != "\x00\x01\x00\x00" && string(data[:4]) != "true" {
		return nil, errors.New("choose a TrueType font (.ttf or OpenType with TrueType outlines)")
	}
	font, err := sfnt.Parse(data)
	if err != nil {
		return nil, err
	}
	if restricted(data) {
		return nil, errors.New("this font restricts PDF embedding")
	}
	family, _ := font.Name(nil, sfnt.NameIDFamily)
	style, _ := font.Name(nil, sfnt.NameIDSubfamily)
	ps, _ := font.Name(nil, sfnt.NameIDPostScript)
	if strings.TrimSpace(family) == "" || ps == "" || len(family) > 128 || strings.ContainsAny(ps, " \t\r\n/()[]{}%<>#") {
		return nil, errors.New("invalid font name")
	}
	style = strings.ToLower(style)
	format := Format{Family: family, Bold: strings.Contains(style, "bold"), Italic: strings.Contains(style, "italic") || strings.Contains(style, "oblique")}
	return &Face{Format: format, Data: data, Font: font, PostScript: ps}, nil
}

// OS/2 fsType may prohibit embedding or allow bitmaps only.
func restricted(data []byte) bool {
	for i, n := 12, int(binary.BigEndian.Uint16(data[4:6])); n > 0 && i+16 <= len(data); i, n = i+16, n-1 {
		if string(data[i:i+4]) == "OS/2" {
			off := int(binary.BigEndian.Uint32(data[i+8:]))
			return off < 0 || off > len(data)-10 || binary.BigEndian.Uint16(data[off+8:])&0x202 != 0
		}
	}
	return false
}

func Read(r io.Reader) (*Face, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	face, err := Parse(data)
	if err == nil && face.Standard() != "" {
		return nil, errors.New("this family name is reserved for PDF standard fonts")
	}
	return face, err
}

func (face *Face) Save(dir string) error {
	if dir == "" {
		return errors.New("font storage unavailable")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	name := fmt.Sprintf("%x.ttf", sha256.Sum256(face.Data))
	return os.WriteFile(filepath.Join(dir, name), face.Data, 0600)
}
