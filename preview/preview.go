// Package kfpreview holds the KeyForge settings of the preview images: the
// fonts, the logo, the card art and the tiles of each app. The generator is
// the preview package of mklv-ui.
//
// The images of the apps are made at build time with `mage previews`, and
// the kfui package embeds them. A site that draws its own images at run
// time, such as a day of a daily game, uses Spec and Render.
package kfpreview

import (
	"context"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"net/http"
	"sync"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/dmikalova/mklv-ui/theme"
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
	// Cards are the card images, as paths in the public bucket.
	Cards []string
	// Logo shows the KeyForge logo above the title of the wide image.
	Logo bool
	// Tiles is a word in tiles under the subtitle.
	Tiles []preview.Tile
}

// Looks are the looks of the apps by app ID.
var Looks = map[string]Look{
	kfui.Landing: {
		Title:    "keyforge.cards",
		Subtitle: "KeyForge tools, mini games and a rules guide",
		Cards: cards(
			"windsofexchange/221", "callofthearchons/048", "worldscollide/356",
			"menagerie/244", "callofthearchons/351",
		),
	},
	kfui.Learn: {
		Title:    "Learn to play",
		Subtitle: "Your first game in ten minutes. Then search the rules as you play.",
		Logo:     true,
		Cards:    cards("callofthearchons/048", "windsofexchange/221", "callofthearchons/351"),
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
		Cards: cards("callofthearchons/192", "windsofexchange/050", "callofthearchons/077"),
	},
	kfui.KeyFordle: {
		Cards: cards("callofthearchons/296", "callofthearchons/300", "callofthearchons/096"),
		Tiles: word(
			"KEYFORDLE",
			[]color.RGBA{green, yellow, green, red, green, yellow, red, green, green},
		),
	},
	kfui.Chains: {
		Cards: cards("callofthearchons/059", "callofthearchons/325", "callofthearchons/040"),
		Tiles: ChainsTiles,
	},
	kfui.Bingo: {
		Cards: cards("callofthearchons/360", "callofthearchons/258", "ageofascension/333"),
		Tiles: word("BINGO", nil),
	},
}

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
	b, err := kfui.Themes()
	if err != nil {
		return preview.Palette{}, err
	}

	def := b.Config().Default
	for _, t := range b.Themes() {
		if t.Name == def && t.Mode == theme.Dark {
			return preview.PaletteOf(t.Colors)
		}
	}

	return preview.Palette{}, fmt.Errorf("kfpreview: no dark %q theme", def)
})

// Images gets the images of a Spec.
type Images func(ctx context.Context, path string) (image.Image, error)

// BucketImages returns an Images that gets a path from the public bucket.
func BucketImages(client *http.Client) Images {
	return func(ctx context.Context, path string) (image.Image, error) {
		return preview.Fetch(ctx, client, kfui.PublicBucket+path)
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
		Title:    or(l.Title, app.Name),
		Subtitle: or(l.Subtitle, app.Description),
		Footer:   app.Host,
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
