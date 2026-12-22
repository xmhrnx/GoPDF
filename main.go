// Command gopdf is a fast, native PDF editor built with Giode.
package main

import (
	"bytes"
	"gopdf/internal/selfupdate"
	"image"
	"image/png"
	"log"
	"os"
	"runtime/debug"

	"github.com/xmhrnx/giode/v2"

	"gopdf/assets"
	"gopdf/ui/studio"
	"gopdf/ui/theme"
)

// gcPercent is the garbage collector's target heap growth.
const gcPercent = 50

func main() {
	// Rendered pages are large and short-lived: collect garbage sooner
	// than Go's default so the app stays light on memory.
	debug.SetGCPercent(gcPercent)
	if err := theme.RegisterFonts(assets.Fonts, "fonts"); err != nil {
		log.Fatal(err)
	}
	if err := theme.RegisterIcons(assets.Icons, "icons"); err != nil {
		log.Fatal(err)
	}
	scripts, err := theme.RegisterScriptFonts(assets.SignatureFonts, "signature-fonts")
	if err != nil {
		log.Fatal(err)
	}
	theme.Apply(giode.ModeLight)

	logo, err := png.Decode(bytes.NewReader(assets.AppIcon))
	if err != nil {
		log.Fatal(err)
	}
	app := studio.New(logo, scripts)
	win := giode.New(giode.Config{
		Title:     "GoPDF",
		Font:      theme.UIFont,
		Size:      image.Pt(1360, 860),
		MinSize:   image.Pt(900, 560),
		Resizable: true,
		Center:    true,
		NativeFrame: giode.NativeFrame{
			Appearance: giode.FrameAppearanceTheme, // light or dark with the app
			TitleBar:   theme.Surface,
			TitleText:  theme.TextColor,
			Border:     theme.Border,
			Corners:    giode.FrameCornersRound,
		},
		Background: "theme.background",
		Icon:       assets.AppIcon,
		OnFileDrop: app.OnFileDrop,
		OnFileDrag: app.OnFileDrag,
		OnOpenURL:  app.OnOpenURL,
		// The window's close button, Alt+F4 and Cmd+W ask about unsaved work.
		OnCloseRequest:      app.OnClose,
		OnWindowStateChange: app.OnWindowState,
		OnReady:             func() { app.OpenFiles(os.Args[1:]) },
		// The MCP server lets AI agents see and drive the app on this
		// computer; Tools → Allow AI Agents turns it off.
		MCP:        studio.MCPEnabled(),
		MCPOptions: giode.MCPOptions{Name: "GoPDF"},
	})
	app.Attach(win)
	defer selfupdate.Config().Start().Stop()
	if err := win.Run(app.View); err != nil {
		log.Fatal(err)
	}
}
