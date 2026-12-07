package studio

import (
	"image"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// appLogo shows the app icon at size dp.
func appLogo(logo image.Image, size int) giode.Element {
	return giode.Image(logo, giode.Styles{Width: properties.Width(size), Height: properties.Height(size)})
}
