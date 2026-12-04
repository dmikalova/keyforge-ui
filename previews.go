package kfui

import (
	"embed"
	"io/fs"

	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/static"
)

// The preview images of the apps, made by `mage previews` (cmd/kf-previews).
//
//go:embed previews/*.jpg
var previews embed.FS

// The byte limits of the preview images.
const (
	PreviewLimit = 150 << 10
	TileLimit    = 70 << 10
)

// The sizes of the preview images.
const (
	PreviewWidth  = 1200
	PreviewHeight = 630
	TileSize      = 600
)

// previewPrefix is the mount of the previews in the static files of a site:
// the keyforge-ui prefix of the fonts.
const previewPrefix = FontPrefix

// Previews returns the preview images: previews/<app>.jpg, the link
// preview, and previews/<app>-square.jpg, the tile of the landing page.
func Previews() fs.FS { return previews }

// PreviewFile returns the static file name of the link preview of the app,
// such as "kfui/previews/gallery.jpg". Serve it at /og.jpg with
// site.Files.File.
func (a App) PreviewFile() string { return previewPrefix + "previews/" + a.ID + ".jpg" }

// TileFile returns the static file name of the square tile of the app.
func (a App) TileFile() string { return previewPrefix + "previews/" + a.ID + "-square.jpg" }

// OG returns the link preview of the app: the absolute, versioned URL of its
// image, with its size and alt text.
func (a App) OG() layout.OG {
	return layout.OG{
		Image: a.Origin() + static.DefaultBase + a.PreviewFile() + "?v=" + version(
			a.PreviewFile(),
		),
		ImageType:   "image/jpeg",
		ImageAlt:    a.PreviewAlt(),
		ImageWidth:  PreviewWidth,
		ImageHeight: PreviewHeight,
	}
}

// PreviewAlt describes the preview images of the app.
func (a App) PreviewAlt() string {
	return a.Name + ": KeyForge cards and the name of the site"
}

// version returns the version of a preview file, as static gives it.
func version(name string) string {
	b, err := fs.ReadFile(previews, name[len(previewPrefix):])
	if err != nil {
		return ""
	}

	return static.Version(b)
}
