package kfui

import (
	"net/url"
	"strings"
)

// GalleryCardURL is the card page of a card ID or title in the gallery.
func GalleryCardURL(idOrTitle string) string {
	return galleryOrigin() + "/card/" + url.PathEscape(idOrTitle)
}

// PeekURL is the card view of a card ID or title as an HTML fragment from
// the gallery: the standard card view (cardview.Standard). A trigger on
// another site uses it in data-mk-peek when the site has no card data of
// its own. The site puts CardViewCSS in its styles.
func PeekURL(idOrTitle string) string {
	return galleryOrigin() + "/peek/" + url.PathEscape(idOrTitle)
}

func galleryOrigin() string {
	app, _ := AppByID(Gallery)

	return app.Origin()
}

// IconBase is the folder of the shared icons (keyforge-data ADR 0010). Use
// Icon for the address of an icon: it gives the hashed name. The mark icons
// are SVGs in currentColor, for a mask.
const IconBase = PublicBucket + "images/icons/"

// markIcons are the icons that keyforge-data publishes for the deck marks,
// by their slug.
var markIcons = map[string]bool{
	"maverick": true,
	"legacy":   true,
	"unique":   true,
	"revenant": true,
	"skybeast": true,
}

// MarkIcon is the icon URL of a deck mark, such as "maverick", or "".
func MarkIcon(name string) string {
	s := strings.ToLower(name)
	if !markIcons[s] {
		return ""
	}

	return Icon("mark/" + s + ".svg")
}

// keywordIcons are the keywords that keyforge-data publishes an icon for,
// by their slug.
var keywordIcons = map[string]bool{
	"alpha": true, "assault": true, "capture": true, "deploy": true, "elusive": true,
	"entrench": true, "exalt": true, "graft": true, "haunted": true, "hazardous": true,
	"heal": true, "invulnerable": true, "omega": true, "overwhelmed": true, "poison": true,
	"skirmish":      true,
	"splash-attack": true, "steal": true, "taunt": true, "treachery": true,
	"versatile": true,
}

// abilityIcons are the ability triggers that keyforge-data publishes an
// icon for, by their slug (derive.Abilities).
var abilityIcons = map[string]bool{
	"action": true, "beforefight": true, "destroyed": true, "fate": true, "fight": true,
	"leavesplay": true, "omni": true, "play": true, "reap": true, "scrap": true,
}

// AbilityIcon is the icon URL of an ability trigger slug, such as
// "beforefight", or "". The icon is an SVG in currentColor, for a mask.
func AbilityIcon(slug string) string {
	if !abilityIcons[slug] {
		return ""
	}

	return Icon("ability/" + slug + ".svg")
}

// KeywordIcon is the icon URL of a keyword slug, such as "splash-attack",
// or "". The icon is an SVG in currentColor, for a mask.
func KeywordIcon(slug string) string {
	if !keywordIcons[slug] {
		return ""
	}

	return Icon("keyword/" + slug + ".svg")
}

// The CSS classes of font/card.css. A site puts them on an element to show
// its text in a font of the printed cards.
const (
	// ClassStat shows the power, the armor and the Æmber in Bombardier.
	ClassStat = "kf-stat"
	// ClassCardFont shows the type and the traits in KF Card (Ropa Sans).
	ClassCardFont = "kf-card-font"
)
