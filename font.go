package kfui

import (
	"embed"

	"github.com/dmikalova/mklv-ui/layout"
)

// FontPrefix is the name prefix of the keyforge-ui files in the static tree
// of a site. With the default base path, the files are under
// /static/kfui/.
const FontPrefix = "kfui/"

// fontFS holds the heading font, TeutonFett. NewSite mounts it under
// FontPrefix, so the font has a versioned URL with a long cache.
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
