package cardview

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	kfui "github.com/dmikalova/keyforge-ui"
)

// Icon is one icon image. An SVG icon draws with currentColor, so the page
// shows it as a CSS mask in the text color. A webp icon has its own colors.
type Icon struct {
	URL   string
	Mask  bool
	Label string
	// Blank is an empty space the size of an icon. It lines up a value
	// without an icon with the values that have one.
	Blank bool
}

// MaskStyle is the style that sets the mask image of a mask icon. The URL
// has no quotes: templ escapes quotes in a style attribute, and icon URLs
// have no spaces, quotes or parentheses.
func (i Icon) MaskStyle() templ.SafeCSS {
	return templ.SafeCSS("--ico:url(" + i.URL + ")")
}

// maverickIcon is the mark of a maverick card.
var maverickIcon = kfui.Icon("mark/maverick.svg")

// The icons that keyforge-data publishes. A value without an icon shows its
// text only.
var (
	houseIcons = setOf(
		"brobnar", "dis", "ekwidon", "geistoid", "ironyxrebels", "keyraken", "logos", "mars",
		"ouboros", "redemption", "sanctum", "saurian", "shadows", "skyborn", "staralliance",
		"unfathomable", "untamed",
	)
	rarityIcons = setOf(
		"common", "uncommon", "rare", "special", "anomaly", "eviltwin", "skybeast", "revenant",
	)
	setIcons = setOf(
		"aemberskies",
		"ageofascension",
		"anomalyexpansion",
		"callofthearchons",
		"certaindarkness",
		"community",
		"crucibleclash",
		"darktidings",
		"discovery",
		"draconianmeasures",
		"grimreminders",
		"martiancivilwar",
		"massmutation",
		"menagerie",
		"moremutation",
		"propheticvisions",
		"shatteredreality",
		"tokensofchange",
		"unchained2022",
		"vaultmasters2023",
		"vaultmasters2024",
		"vaultmasters2025",
		"vaultmasters2026",
		"windsofexchange",
		"worldscollide",
	)
	typeIcons = setOf(
		"action", "artifact", "creature", "upgrade", "tokencreature", "archonpower", "prophecy",
		"tide",
	)
	// enhanceIcons are the enhance icons that are not houses. Each has a
	// full-color icon in bonus/: the Master Vault bonus icon, traced.
	enhanceIcons = setOf(enhanceOrder...)
)

// enhanceOrder is the order of the enhance icons that are not houses, as
// Master Vault and the card text list them.
var enhanceOrder = []string{"aember", "capture", "damage", "draw", "discard", "power"}

// houseParents maps a faction without an icon of its own to its house:
// Elders is a Mars faction.
var houseParents = map[string]string{"elders": "mars", "ironyxrebels": "mars"}

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}

	return m
}

// The icons of the groups without a house: the reference cards, and the
// other cards without a house. They draw in the text color.
var (
	referenceIcon = kfui.Icon("house/reference.svg")
	otherIcon     = kfui.Icon("house/other.svg")
	// darknessIcon is a trace of the Certain Darkness store map marker. It has
	// no round badge, so it draws in the text color.
	darknessIcon = kfui.Icon("house/darkness.svg")
)

// HouseIcon returns the round house badge of a house slug, as on the Master
// Vault deck page, or the zero Icon (keyforge-data ADR 0013). The slug
// "none" is a card without a house, and "reference" is a reference card.
func HouseIcon(slug, label string) Icon {
	switch slug {
	case "none":
		return Icon{URL: otherIcon, Mask: true, Label: label}
	case "reference":
		return Icon{URL: referenceIcon, Mask: true, Label: label}
	case "darkness":
		return Icon{URL: darknessIcon, Mask: true, Label: label}
	}

	// A faction without its own icon (Elders) shows the icon of its house.
	if parent, ok := houseParents[slug]; ok && !houseIcons[slug] {
		return HouseIcon(parent, label)
	}

	if !houseIcons[slug] {
		return Icon{}
	}

	return Icon{URL: kfui.Icon("house-circle/" + slug + ".webp"), Label: label}
}

// RarityIcon returns the icon of a rarity, or the zero Icon. The rarity
// Token Creature uses the token creature type icon.
func RarityIcon(rarity string) Icon {
	r := strings.ToLower(rarity)
	if r == "token creature" {
		return Icon{URL: kfui.Icon("type/tokencreature.svg"), Mask: true, Label: rarity}
	}

	r = strings.ReplaceAll(r, " ", "")
	if !rarityIcons[r] {
		return Icon{}
	}

	return Icon{URL: kfui.Icon("rarity/" + r + ".svg"), Mask: true, Label: rarity}
}

// SetIcon returns the icon of a set slug, or the zero Icon.
func SetIcon(slug, label string) Icon {
	if !setIcons[slug] {
		return Icon{}
	}

	return Icon{URL: kfui.Icon("set/" + slug + ".svg"), Mask: true, Label: label}
}

// TypeIcon returns the icon of a card type, or the zero Icon. The type
// "The Tide" has the tide icon.
func TypeIcon(typ, label string) Icon {
	t := strings.ReplaceAll(strings.ToLower(typ), " ", "")
	if t == "thetide" {
		t = "tide"
	}
	if t == "reference" {
		return Icon{URL: referenceIcon, Mask: true, Label: label}
	}

	if !typeIcons[t] {
		return Icon{}
	}

	return Icon{URL: kfui.Icon("type/" + t + ".svg"), Mask: true, Label: label}
}

// StatIcon returns the icon of "Power", "Armor" or "Æmber".
func StatIcon(stat string) Icon {
	switch stat {
	case "Power":
		return Icon{URL: kfui.Icon("stat/power-badge.svg"), Label: stat}
	case "Armor":
		return Icon{URL: kfui.Icon("stat/armor-badge.svg"), Label: stat}
	case "Æmber":
		return Icon{URL: kfui.Icon("stat/aember.svg"), Label: stat}
	}

	return Icon{}
}

// EnhanceIcon returns the icon of an enhance key: a bonus icon, such as
// "capture", or the icon of a house.
func EnhanceIcon(key, label string) Icon {
	// The Enhance text prints a red outline for +1 power, not the power
	// counter that bonus/power.svg shows.
	if key == "power" {
		return Icon{URL: kfui.Icon("bonus/enhance-power.svg"), Label: label}
	}

	if enhanceIcons[key] {
		return Icon{URL: kfui.Icon("bonus/" + key + ".svg"), Label: label}
	}

	return HouseIcon(key, label)
}

// referenceTypes are the type names of the reference card groups of
// keyforge-data (card.Group). A reference card is not one of the four card
// types: its group tells its kind.
var referenceTypes = map[string]string{
	"prophecy":    "Prophecy",
	"thetide":     "Tide",
	"archonpower": "Archon Power",
}

// ReferenceType returns the type name of a reference card group, such as
// "Prophecy" for the group "prophecy", or "". A deck house of a reference
// card is its group too.
func ReferenceType(group string) string {
	return referenceTypes[strings.ToLower(group)]
}

// TypeValue returns the type of a card as a value: the name and the icon.
// typ is the type key of keyforge-data, such as "creature", and label is
// the name that the site shows for it. A reference card of a known group
// shows the kind of the group: a prophecy shows "Prophecy" with the
// prophecy icon, and the tide shows "Tide" with the tide icon.
func TypeValue(typ, group, label string) Value {
	if strings.EqualFold(typ, "reference") {
		if t := ReferenceType(group); t != "" {
			return Value{Value: t, Icon: TypeIcon(t, t)}
		}
	}

	return Value{Value: label, Icon: TypeIcon(typ, label)}
}

// EnhanceValues returns the Enhance row of a card: one value for each
// enhance key, with the icon once for each enhancement. The bonus icons
// come first in the card text order, then the houses by key. name gives
// the name of a key, such as "Capture". The term of a value is the gallery
// filter of the count, such as "enhance:capture=2".
func EnhanceValues(counts map[string]int, name func(key string) string) []Value {
	rank := func(k string) int {
		if i := slices.Index(enhanceOrder, k); i >= 0 {
			return i
		}

		return len(enhanceOrder)
	}

	keys := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a, b))
	})

	out := make([]Value, 0, len(keys))

	for _, k := range keys {
		if counts[k] <= 0 {
			continue
		}

		n, c := name(k), strconv.Itoa(counts[k])
		out = append(out, Value{
			Value: c + " " + n, Icon: EnhanceIcon(k, n), Repeat: counts[k],
			Term: "enhance:" + k + "=" + c,
		})
	}

	return out
}
