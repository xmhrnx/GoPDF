package studio

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"gopdf/assets"
	"gopdf/internal/typeface"
)

func fontDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, appFolder, "fonts")
}

// Inter and the script faces are already registered with Giode by main.
func (s *Studio) loadFonts() {
	inter, _ := assets.Fonts.ReadFile("fonts/Inter-Regular.ttf")
	if f, err := typeface.Parse(inter); err == nil {
		typeface.Register(f)
	}
	for _, script := range s.scripts {
		if f, err := typeface.Parse(script.Data); err == nil {
			f.Family = script.Name
			typeface.Register(f)
		}
	}
	dir := fontDir()
	if dir == "" {
		return
	}
	names, _ := os.ReadDir(dir)
	for _, entry := range names {
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".ttf" {
			continue
		}
		f, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		face, err := typeface.Read(f)
		f.Close()
		if err == nil {
			err = installFont(face, false)
		}
		if err != nil {
			log.Printf("loading %s: %v", entry.Name(), err)
		}
	}
}

func installFont(face *typeface.Face, save bool) error {
	if existing := face.Resolve(); existing != nil && existing.Format == face.Format {
		if bytes.Equal(existing.Data, face.Data) {
			return nil
		}
		return fmt.Errorf("a different %s font is already installed for that style", face.Family)
	}
	file := giode.FontFile{Family: face.Family, Data: face.Data, Italic: face.Italic}
	if face.Bold {
		file.Weight = "bold"
	}
	if save {
		if err := face.Save(fontDir()); err != nil {
			return err
		}
	}
	if err := giode.RegisterFont(file); err != nil {
		return err
	}
	typeface.Register(face)
	return nil
}

func (s *Studio) importFonts() {
	var faces []*typeface.Face
	var manual bool
	s.runBackground("Reading fonts", func() error {
		picked, err := files.Pick(context.Background(), s.win, files.PickOptions{Types: []string{"ttf", "otf"}, Multiple: true})
		if err != nil {
			if isCanceled(err) {
				return err
			}
			manual = true
			return nil
		}
		for _, file := range picked {
			defer file.Close()
		}
		for _, file := range picked {
			face, err := typeface.Read(file)
			if err != nil {
				return fmt.Errorf("%s: %w", file.Name, err)
			}
			faces = append(faces, face)
		}
		return nil
	}, func() {
		if manual {
			f := s.ui.inspector.fonts
			f.manual = true
			f.path.Focus()
			return
		}
		s.addFonts(faces)
	})
}

func (s *Studio) importPath(path string) {
	var face *typeface.Face
	s.runBackground("Reading font", func() error {
		f, err := os.Open(strings.TrimSpace(path))
		if err != nil {
			return err
		}
		defer f.Close()
		face, err = typeface.Read(f)
		return err
	}, func() { s.addFonts([]*typeface.Face{face}) })
}

func (s *Studio) addFonts(faces []*typeface.Face) {
	for _, face := range faces {
		if err := installFont(face, true); err != nil {
			s.showError(err)
			return
		}
	}
	if len(faces) == 0 {
		return
	}
	section := s.ui.inspector.fonts
	section.path.Blur()
	section.path.SetText("")
	section.manual = false
	s.chooseFace(faces[0].Format)
	s.toasts.Show(giode.ToastSuccess, "Imported "+faces[0].Family)
}
