package kfui

import (
	"embed"
	"io/fs"
	"math/rand/v2"
	"strconv"

	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/static"
)

// The preview images of the apps, made by `mage previews` (cmd/kf-previews).
//
//go:embed previews/*.webp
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

// Previews returns the preview images, all WebP: previews/<app>.webp, the
// link preview, and the picture of the landing page tile:
// previews/<app>-tile.webp with its alpha mask previews/<app>-mask.webp.
func Previews() fs.FS { return previews }

// PreviewFile returns the static file name of the link preview of the app,
// such as "kfui/previews/gallery.webp". Serve it at /og.webp with
// site.Files.File.
func (a App) PreviewFile() string { return previewPrefix + "previews/" + a.ID + ".webp" }

// TileFile returns the static file name of the picture of the square tile
// of the app: a WebP without background or title. Show it with TileMaskFile
// as its CSS mask over the theme colors, and the PreviewTitle in HTML, so
// the tile follows the theme of the reader.
func (a App) TileFile() string { return previewPrefix + "previews/" + a.ID + "-tile.webp" }

// DecklistBlankFile returns the static file name of the deck list without a
// deck, at the size of decklist.Tile. Show it behind a deck list image, so
// the frame shows while the image loads.
func DecklistBlankFile() string { return previewPrefix + "previews/decklist-blank.webp" }

// TileMaskFile returns the static file name of the alpha mask of the tile
// picture, a WebP.
func (a App) TileMaskFile() string { return previewPrefix + "previews/" + a.ID + "-mask.webp" }

// previewTitles are the preview titles that are not the app name.
var previewTitles = map[string]string{
	Learn: "Learn to play",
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
		ImageType:   "image/webp",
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
	Landing:   "KF Cards: a fan of KeyForge cards",
	Learn:     "Learn to play: a KeyForge card with labels on its house, Æmber bonus, power and armor",
	Decks:     "Decks: a fan of KeyForge cards",
	Gallery:   "Cards: a fan of KeyForge cards",
	Amasser:   "Amasser: decks go from Master Vault through Amasser to Decks of KeyForge and The Crucible Online",
	KeyFordle: "KeyFordle: a face-down card with clues for house, power and set",
	Chains:    "Chains: 16 KeyForge cards in a 4 by 4 grid",
	Bingo:     "Bingo: a board of KeyForge bingo spots with key tokens, one spot from a bingo",
}

// The paths of a live tile on the host of its app: the picture, such as the
// board of the day, and its mask, both WebP. They answer with CORS, so the
// landing page can use the mask.
const (
	LiveTilePath = "/og/tile.webp"
	LiveMaskPath = "/og/mask.webp"
)

// The old paths of a live tile. A site serves them too, with the WebP
// images, while a landing page of an older version can still ask for them.
const (
	OldLiveTilePath = "/og/tile.jpg"
	OldLiveMaskPath = "/og/tile.png"
)

// LiveTilePaths are the paths that a site with a live tile serves.
var LiveTilePaths = []string{LiveTilePath, LiveMaskPath, OldLiveTilePath, OldLiveMaskPath}

// IsLiveMask is true for the path of the mask of a live tile.
func IsLiveMask(path string) bool {
	return path == LiveMaskPath || path == OldLiveMaskPath
}

// liveTiles are the apps whose tile shows the content of the day: their
// sites serve LiveTilePath and LiveMaskPath.
var liveTiles = map[string]bool{Chains: true, Bingo: true}

// randomTiles are the apps whose tile shows random content, such as random
// cards: a seed in TileSeedParam picks the content. Their sites serve
// LiveTilePath and LiveMaskPath with kfpreview.RandomTile.
var randomTiles = map[string]bool{Gallery: true}

// TileSeeds is the number of seeds of a random tile: a seed is 0 to
// TileSeeds-1. A small number keeps the caches of the sites small and hot.
const TileSeeds = 1000

// TileSeedParam is the query parameter of the seed of a random tile.
const TileSeedParam = "s"

// tileVersion is the version of the drawing of the random tiles, in the
// "v" query parameter. A seed URL keeps its image in the caches for a
// year, so a new drawing needs a new URL. Change it with each change to
// the drawing of a random tile.
const tileVersion = "2"

// RandomTileSeed returns a new seed of a random tile. The landing page gives
// the same seed to the picture and to the mask, so they match.
func RandomTileSeed() int { return rand.IntN(TileSeeds) }

// ParseTileSeed returns the seed in v, and false if v is not a number from
// 0 to TileSeeds-1.
func ParseTileSeed(v string) (int, bool) {
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n >= TileSeeds {
		return 0, false
	}

	return n, true
}

// LiveTile returns the URLs of the live tile of the app, and false if the
// tile of the app is the static picture of TileFile. A random tile gets the
// seed and the drawing version in its URLs. The other live tiles do not use
// the seed.
func (a App) LiveTile(seed int) (img, mask string, ok bool) {
	switch {
	case randomTiles[a.ID]:
		q := "?" + TileSeedParam + "=" + strconv.Itoa(seed) + "&v=" + tileVersion

		return a.Origin() + LiveTilePath + q, a.Origin() + LiveMaskPath + q, true
	case liveTiles[a.ID]:
		return a.Origin() + LiveTilePath, a.Origin() + LiveMaskPath, true
	default:
		return "", "", false
	}
}

// RandomDecklistPath is the path of a random deck list image on the Decks
// host. The seed in TileSeedParam picks the deck. The answer is a redirect
// to the deck list image of the deck, at its versioned URL. The redirect
// stays in the caches for a short time only, and the image for a year.
const RandomDecklistPath = "/random/decklist.webp"

// The size of a deck list image, as the attributes of its img.
const (
	DecklistWidth  = 1200
	DecklistHeight = 860
)

// RandomDecklist returns the URL of a random deck list image for the tile
// of the app, and false if the tile of the app is not a deck list. Only the
// Decks tile is a deck list. The image is the real deck list image of a
// deck, not a tile picture, so it has no mask.
func (a App) RandomDecklist(seed int) (string, bool) {
	if a.ID != Decks {
		return "", false
	}

	return a.Origin() + RandomDecklistPath + "?" + TileSeedParam + "=" + strconv.Itoa(seed), true
}
