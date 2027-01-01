package kfui

import (
	"embed"

	"github.com/dmikalova/mklv-ui/layout"
)

// FontPrefix is the name prefix of the keyforge-ui files in the static tree
// of a site. With the default base path, the files are under
// /static/kfui/.
const FontPrefix = "kfui/"

// fontFS holds the heading font, TeutonFett, the card fonts with their
// style sheet (CardFontsCSS), and the style sheet of the card view
// (CardViewCSS). NewSite mounts it under FontPrefix, so the files have
// versioned URLs with a long cache.
//
//go:embed font style script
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
	// Teuton has Latin letters only. A sans-serif fallback draws CJK, Thai, and
	// the other scripts closer to the rest of the page than "serif" does.
	Fallback: `-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Noto Sans", sans-serif`,
}

// CardFontsCSS is the style sheet of the card fonts (docs/fonts.md). NewSite
// puts it before the style sheets of the site. It sets two CSS custom
// properties on :root:
//
//   - --kf-font-stat: Bombardier, the font of the power and the armor
//     numbers.
//   - --kf-font-card: KF Card, our modified Ropa Sans, the font of the type
//     line and the traits.
//
// A browser gets a font file only when a page shows text in the font.
const CardFontsCSS = FontPrefix + "font/card.css"

// CardViewCSS is the style sheet of the card view of the cardview package.
// A site that shows the card view puts it in its styles (Site.Styles),
// after the style sheet of mklv-ui peek.
const CardViewCSS = FontPrefix + "style/cardview.css"

// PageCSS is the style sheet of the page color, --page. NewSite puts it
// before the style sheets of the site, so every site has the same page.
const PageCSS = FontPrefix + "style/page.css"

// SearchDocCSS is the style sheet of the search examples of searchdoc. A
// site that shows them puts it in its styles, with mklv-ui facets.CSS for
// the order icons.
const SearchDocCSS = FontPrefix + "style/searchdoc.css"

// SearchDocJS is the script of the search examples of searchdoc: the sort
// button of a table and the first-visit dialog. A site that shows them puts
// it in its scripts.
const SearchDocJS = FontPrefix + "script/searchdoc.js"
