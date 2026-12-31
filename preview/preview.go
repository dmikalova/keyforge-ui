// Package kfpreview holds the KeyForge settings of the preview images: the
// fonts, the logo, the card art and the tiles of each app. The generator is
// the preview package of mklv-ui.
//
// The images of the apps are made at build time with `mage previews`, and
// the kfui package embeds them. A site that draws its own images at run
// time, such as a day of a daily game, uses Spec and Render.
//
// The WebP encoder is gen2brain/webp. Build a static binary that imports
// this package with the nodynamic tag: without it, the binary loads libwebp
// at run time and cannot start in a static image.
package kfpreview

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"net/http"
	"sync"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/dmikalova/mklv-ui/theme"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/font/opentype"

	kfui "github.com/dmikalova/keyforge-ui"
)

// The title font of KeyForge, Teuton Fett.
//
//go:embed fonts/TeutonFett-Regular.ttf
var teutonFett []byte

// titleScale makes Teuton Fett, a narrow font, as large as Inter Bold.
const titleScale = 1.18

// LogoPath is the KeyForge logo in the public bucket.
const LogoPath = "images/art/logo/keyforge-flat.webp"

// CodexArt is the art of Codex of True Names, the picture of Codex.
const CodexArt = "images/art/card/codex-of-true-names.webp"

// The tile colors of the word games.
var (
	green  = color.RGBA{0x3d, 0x8b, 0x4f, 0xff}
	yellow = color.RGBA{0xc9, 0xa2, 0x27, 0xff}
	red    = color.RGBA{0xb3, 0x3b, 0x2e, 0xff}
	white  = color.RGBA{0xff, 0xff, 0xff, 0xff}
)

// Look is what the images of one app show, in addition to the name, the
// description and the host of the app.
type Look struct {
	// Title replaces the name of the app, such as "Learn to play".
	Title string
	// Subtitle replaces the description of the app.
	Subtitle string
	// Cards are the images of the picture, as paths in the public bucket:
	// card images, and the art and tokens that Draw uses.
	Cards []string
	// Draw makes the picture from the loaded Cards, in their order. A look
	// without Draw shows the cards in a fan.
	Draw func(imgs []image.Image) preview.Art
	// Logo shows the KeyForge logo above the title of the wide image.
	Logo bool
	// Tiles is a word in tiles under the subtitle.
	Tiles []preview.Tile
}

// Looks are the looks of the apps by app ID.
var Looks = map[string]Look{
	kfui.Landing: {
		Subtitle: "KeyForge tools, mini games and a rules guide",
		Cards: cards(
			"windsofexchange/221", "callofthearchons/048", "worldscollide/356",
			"menagerie/244", "callofthearchons/351",
		),
	},
	kfui.Learn: {
		Subtitle: "Your first game in ten minutes. Then search the rules as you play.",
		Logo:     true,
		Cards:    cards("vaultmasters2024/385"),
		Draw:     func(imgs []image.Image) preview.Art { return Anatomy(imgs[0], CardLabels) },
	},
	kfui.Codex: {
		Title:    "KeyForge rules search",
		Subtitle: "Every rule, FAQ, timing step and commentary in one search.",
		Cards:    []string{CodexArt},
		Draw:     func(imgs []image.Image) preview.Art { return TornPicture(imgs[0]) },
	},
	kfui.Decks: {
		Cards: cards(
			"callofthearchons/308", "callofthearchons/345", "callofthearchons/048",
			"worldscollide/170", "callofthearchons/039",
		),
	},
	kfui.Gallery: {
		Cards: cards(
			"ageofascension/108", "worldscollide/050", "callofthearchons/037",
			"ageofascension/320", "callofthearchons/232",
		),
	},
	kfui.Amasser: {
		Cards: []string{
			"images/icons/site/keyforging.webp",
			"images/icons/site/decksofkeyforge.webp",
			"images/icons/site/thecrucible.webp",
		},
		Draw: func(imgs []image.Image) preview.Art { return Flow(AmasserFlow(imgs), 1) },
	},
	kfui.DiscordBot: {
		Cards: cards(
			"callofthearchons/232", "ageofascension/108", "worldscollide/050",
			"callofthearchons/037", "callofthearchons/345",
		),
	},
	kfui.KeyFordle: {
		Draw: func([]image.Image) preview.Art { return CardBack(KeyFordleClues) },
	},
	kfui.Chains: {
		Subtitle: "Find the 4 groups in 16 KeyForge cards. A new puzzle every day.",
		Cards: cards(
			"callofthearchons/001", "callofthearchons/008", "callofthearchons/015",
			"callofthearchons/022", "callofthearchons/037", "callofthearchons/040",
			"callofthearchons/048", "callofthearchons/059", "callofthearchons/077",
			"callofthearchons/096", "callofthearchons/192", "callofthearchons/232",
			"callofthearchons/296", "callofthearchons/300", "callofthearchons/325",
			"callofthearchons/345",
		),
		Draw:  func(imgs []image.Image) preview.Art { return CardGrid(imgs, 4) },
		Tiles: ChainsTiles,
	},
	kfui.Bingo: {
		Draw: func([]image.Image) preview.Art {
			st, _ := PageBoardStyle()

			return Board(OneAway(SampleBoard, 5, 7), 5, st)
		},
		Tiles: word("BINGO", nil),
	},
}

// CardLabels are the labels of the parts of Bombyx on the Learn
// preview. The pins are measured on the card frame, as in the card anatomy
// of keyforge-learn.
var CardLabels = []Callout{
	{Text: "House", X: 0.1, Y: 0.07, Row: 0.1},
	{Text: "Æmber bonus", X: 0.11, Y: 0.185, Row: 0.27},
	{Text: "Power", X: 0.11, Y: 0.58, Row: 0.58},
	{Text: "Name", X: 0.62, Y: 0.555, Right: true, Row: 0.36},
	{Text: "Armor", X: 0.88, Y: 0.58, Right: true, Row: 0.58},
	{Text: "Traits", X: 0.6, Y: 0.665, Right: true, Row: 0.78},
	{Text: "Card text", X: 0.3, Y: 0.76, Row: 0.86},
}

// AmasserFlow is the path of the decks: from Master Vault, through Amasser,
// to Decks of KeyForge, The Crucible Online and KF Cards. Icons are the
// icons of Master Vault, Decks of KeyForge and The Crucible Online.
func AmasserFlow(icons []image.Image) [][]Step {
	icon := func(i int) image.Image {
		if i < len(icons) {
			return icons[i]
		}

		return nil
	}

	return [][]Step{
		{{Text: "Master Vault", Icon: icon(0)}},
		{{Text: "Amasser"}},
		{
			{Text: "Decks of KeyForge", Icon: icon(1)},
			{Text: "The Crucible Online", Icon: icon(2)},
			{Text: "KF Cards", Icon: Mark()},
		},
	}
}

// KeyFordleClues are the clues of a guess on the KeyFordle preview.
var KeyFordleClues = []Chip{
	{Text: "House ✓", Fill: green},
	{Text: "Power ↑", Fill: yellow},
	{Text: "Set ↓", Fill: red},
}

// SampleBoard is a 5×5 bingo board for the static Bingo preview.
var SampleBoard = func() []BoardCell {
	spots := []string{
		"Forge a key", "Chain 3", "Steal 2", "Archive 3", "Ward",
		"Taunt", "Purge a card", "Exalt", "Elusive", "Check",
		"Capture 3", "Enrage", "Play 5 cards", "Ready", "Poison",
		"Board wipe", "Splash", "Stun", "Hazardous", "Deploy",
		"Assault", "Tide", "Omni", "Alpha", "Fight 3 times",
	}

	out := make([]BoardCell, len(spots))
	for i, s := range spots {
		out[i] = BoardCell{Text: s}
	}

	return out
}()

// ChainsTiles are the 4 group colors of Chains.
var ChainsTiles = []preview.Tile{
	{Fill: color.RGBA{0xf9, 0xdf, 0x6d, 0xff}},
	{Fill: color.RGBA{0xa0, 0xc3, 0x5a, 0xff}},
	{Fill: color.RGBA{0xb0, 0xc4, 0xef, 0xff}},
	{Fill: color.RGBA{0xba, 0x81, 0xc5, 0xff}},
}

// cards returns the bucket paths of card images, given as "<set>/<number>".
func cards(ids ...string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = "images/cards/" + id + ".webp"
	}

	return out
}

// word returns the letters of w as tiles in the fills. A nil fills gives
// every tile the zero fill, which Spec replaces with the title color.
func word(w string, fills []color.RGBA) []preview.Tile {
	out := make([]preview.Tile, 0, len(w))
	for i, r := range w {
		t := preview.Tile{Text: string(r), Ink: white}
		if i < len(fills) {
			t.Fill = fills[i]
		}

		out = append(out, t)
	}

	return out
}

// Fonts returns the fonts of the images: Teuton Fett for the title, and the
// Inter default of mklv-ui for the other text.
var Fonts = sync.OnceValues(func() (preview.Fonts, error) {
	f, err := opentype.Parse(teutonFett)
	if err != nil {
		return preview.Fonts{}, err
	}

	return preview.Fonts{Title: f, TitleScale: titleScale}, nil
})

// Palette returns the palette of the default theme, in dark mode.
var Palette = sync.OnceValues(func() (preview.Palette, error) {
	t, err := darkTheme()
	if err != nil {
		return preview.Palette{}, err
	}

	return preview.PaletteOf(t.Colors)
})

// Roles returns the role colors of the default theme, in dark mode.
var Roles = sync.OnceValues(func() (map[theme.Role]color.RGBA, error) {
	t, err := darkTheme()
	if err != nil {
		return nil, err
	}

	out := map[theme.Role]color.RGBA{}
	for r, hex := range t.Colors {
		var v uint32
		if _, err := fmt.Sscanf(hex, "#%06x", &v); err != nil {
			return nil, fmt.Errorf("kfpreview: role %s: %w", r, err)
		}

		out[r] = color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
	}

	return out, nil
})

// Mark returns the KF Cards mark of the default dark theme, or nil if it
// does not draw.
func Mark() image.Image {
	t, err := darkTheme()
	if err != nil {
		return nil
	}

	var b bytes.Buffer
	if err := theme.WriteFavicon(&b, kfui.Favicon(), t); err != nil {
		return nil
	}

	icon, err := oksvg.ReadIconStream(&b, oksvg.IgnoreErrorMode)
	if err != nil {
		return nil
	}

	const px = 128

	icon.SetTarget(0, 0, px, px)
	img := image.NewRGBA(image.Rect(0, 0, px, px))
	icon.Draw(rasterx.NewDasher(px, px, rasterx.NewScannerGV(px, px, img, img.Bounds())), 1)

	return img
}

// darkTheme returns the default theme in dark mode.
func darkTheme() (theme.Theme, error) {
	b, err := kfui.Themes()
	if err != nil {
		return theme.Theme{}, err
	}

	def := b.Config().Default
	for _, t := range b.Themes() {
		if t.Name == def && t.Mode == theme.Dark {
			return t, nil
		}
	}

	return theme.Theme{}, fmt.Errorf("kfpreview: no dark %q theme", def)
}

// Images gets the images of a Spec.
type Images func(ctx context.Context, path string) (image.Image, error)

// BucketImages returns an Images that gets a path from the public bucket.
func BucketImages(client *http.Client) Images {
	return func(ctx context.Context, path string) (image.Image, error) {
		return preview.Fetch(ctx, client, kfui.BucketURL(path))
	}
}

// Spec returns the spec of an app with the look l. An empty Title,
// Subtitle or Footer of l takes the name, the description or the host of
// the app. It fails if an image does not load, so an image never shows
// missing art.
func Spec(ctx context.Context, app kfui.App, l Look, get Images) (preview.Spec, error) {
	fonts, err := Fonts()
	if err != nil {
		return preview.Spec{}, err
	}

	pal, err := Palette()
	if err != nil {
		return preview.Spec{}, err
	}

	s := preview.Spec{
		Title:    or(l.Title, app.PreviewTitle()),
		Subtitle: or(l.Subtitle, app.Description),
		Footer:   app.Host + app.Path,
		Tiles:    tiles(l.Tiles, pal),
		Palette:  pal,
		Fonts:    fonts,
	}

	paths := l.Cards
	if l.Logo {
		paths = append([]string{LogoPath}, paths...)
	}

	imgs, err := load(ctx, get, paths)
	if err != nil {
		return preview.Spec{}, err
	}

	if l.Logo {
		s.Logo, imgs = imgs[0], imgs[1:]
	}

	s.Cards = imgs
	if l.Draw != nil {
		s.Art, s.Cards = l.Draw(imgs), nil
	}

	return s, nil
}

// tiles gives a tile without a fill the title color, with the dark surface
// as its ink.
func tiles(ts []preview.Tile, p preview.Palette) []preview.Tile {
	out := make([]preview.Tile, len(ts))
	for i, t := range ts {
		if t.Fill == (color.RGBA{}) {
			t.Fill, t.Ink = p.Title, p.Bottom
		}

		out[i] = t
	}

	return out
}

// load gets the images at once. Any error fails the whole load.
func load(ctx context.Context, get Images, paths []string) ([]image.Image, error) {
	out := make([]image.Image, len(paths))
	errs := make([]error, len(paths))

	var wg sync.WaitGroup

	for i, p := range paths {
		wg.Go(func() { out[i], errs[i] = get(ctx, p) })
	}

	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	return out, nil
}

func or(a, b string) string {
	if a != "" {
		return a
	}

	return b
}

// CachedImages returns an Images that keeps each image that get loads, so a
// site that draws its previews at run time loads each image once. A failed
// load is not kept.
func CachedImages(get Images) Images {
	var (
		mu   sync.Mutex
		imgs = map[string]image.Image{}
	)

	return func(ctx context.Context, path string) (image.Image, error) {
		mu.Lock()
		img, ok := imgs[path]
		mu.Unlock()

		if ok {
			return img, nil
		}

		img, err := get(ctx, path)
		if err != nil {
			return nil, err
		}

		mu.Lock()
		imgs[path] = img
		mu.Unlock()

		return img, nil
	}
}

// TileLayer draws the picture of the landing page tile of a spec: a WebP of
// its colors and a WebP of its alpha (preview.RenderLayer and SplitWebP).
// A site that serves a live tile, such as the board of the day, serves both.
func TileLayer(s preview.Spec) (img, mask []byte, err error) {
	layer, err := preview.RenderLayer(s, preview.Square)
	if err != nil {
		return nil, nil, err
	}

	return SplitWebP(layer, kfui.TileLimit, MethodLive)
}
