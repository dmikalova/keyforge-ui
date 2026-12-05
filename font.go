package kfui

import (
	"embed"

	"github.com/dmikalova/mklv-ui/layout"
)

// FontPrefix is the name prefix of the keyforge-ui files in the static tree
// of a site. With the default base path, the files are under
// /static/kfui/.
const FontPrefix = "kfui/"

// fontFS holds the heading font, TeutonFett, and the card fonts with their
// style sheet (CardFontsCSS). NewSite mounts it under FontPrefix, so the
// fonts have versioned URLs with a long cache.
//
//go:embed font
var fontFS embed.FS

// HeadingFont is the KeyForge heading font: TeutonFett on the page name in
// the header and on h1. A site uses var(--mk-font-heading) on its other
// headings. The face has one weight, 400, so the browser does not make a
// fake bold.
var HeadingFont = layout.HeadingFont{
	Family:  "TeutonFett",
	File:    layout.Font{Name: FontPrefix + "font/TeutonFett-Regular.woff", Type: "font/woff"},
	Weight:  400,
	Preload: true,
}

// CardFontsCSS is the style sheet of the card fonts (docs/fonts.md). NewSite
// puts it before the style sheets of the site. It sets two CSS custom
// properties on :root:
//
//   - --kf-font-stat: Bombardier, the font of the power and the armor
//     numbers.
//   - --kf-font-card: Ropa Sans, the font of the type line and the traits.
//
// A browser gets a font file only when a page shows text in the font.
const CardFontsCSS = FontPrefix + "font/card.css"
