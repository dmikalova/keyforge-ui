package kfui

import (
	"embed"
	"io/fs"

	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/static"
)

// The preview images of the apps, made by `mage previews` (cmd/kf-previews).
//
//go:embed previews/*.jpg previews/*.png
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
// preview, and the picture of the landing page tile: previews/<app>-tile.jpg
// with its alpha mask previews/<app>-tile.png.
func Previews() fs.FS { return previews }

// PreviewFile returns the static file name of the link preview of the app,
// such as "kfui/previews/gallery.jpg". Serve it at /og.jpg with
// site.Files.File.
func (a App) PreviewFile() string { return previewPrefix + "previews/" + a.ID + ".jpg" }

// TileFile returns the static file name of the picture of the square tile
// of the app: a JPEG without background or title. Show it with TileMaskFile
// as its CSS mask over the theme colors, and the PreviewTitle in HTML, so
// the tile follows the theme of the reader.
func (a App) TileFile() string { return previewPrefix + "previews/" + a.ID + "-tile.jpg" }

// TileMaskFile returns the static file name of the alpha mask of the tile
// picture, a PNG.
func (a App) TileMaskFile() string { return previewPrefix + "previews/" + a.ID + "-tile.png" }

// previewTitles are the preview titles that are not the app name.
var previewTitles = map[string]string{
	Landing: "keyforge.cards",
	Learn:   "Learn to play",
}

// PreviewTitle returns the large title of the previews of the app, such as
// "Learn to play". The default is the app name.
func (a App) PreviewTitle() string {
	if t, ok := previewTitles[a.ID]; ok {
		return t
	}

	return a.Name
}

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
	return previewAlts[a.ID]
}

// version returns the version of a preview file, as static gives it.
func version(name string) string {
	b, err := fs.ReadFile(previews, name[len(previewPrefix):])
	if err != nil {
		return ""
	}

	return static.Version(b)
}

// previewAlts describe the link previews of the apps.
var previewAlts = map[string]string{
	Landing:   "keyforge.cards: a fan of KeyForge cards",
	Learn:     "Learn to play: a KeyForge card with labels on its house, Æmber bonus, power and armor",
	Decks:     "Decks: a fan of KeyForge cards",
	Gallery:   "Cards: a fan of KeyForge cards",
	Amasser:   "Amasser: decks go from Master Vault through Amasser to Decks of KeyForge and The Crucible Online",
	KeyFordle: "KeyFordle: a face-down card with clues for house, power and set",
	Chains:    "Chains: 16 KeyForge cards in a 4 by 4 grid",
	Bingo:     "Bingo: a board of KeyForge bingo spots with key tokens, one spot from a bingo",
}

// The paths of a live tile on the host of its app: the picture of today,
// such as the board of the day, and its mask. They answer with CORS, so the
// landing page can use the mask.
const (
	LiveTilePath = "/og/tile.jpg"
	LiveMaskPath = "/og/tile.png"
)

// liveTiles are the apps whose tile shows the content of the day: their
// sites serve LiveTilePath and LiveMaskPath.
var liveTiles = map[string]bool{Chains: true, Bingo: true}

// LiveTile returns the URLs of the live tile of the app, and false if the
// tile of the app is the static picture of TileFile.
func (a App) LiveTile() (img, mask string, ok bool) {
	if !liveTiles[a.ID] {
		return "", "", false
	}

	return a.Origin() + LiveTilePath, a.Origin() + LiveMaskPath, true
}
