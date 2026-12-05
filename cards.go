package kfui

import (
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/peek"
)

// Card is what a site knows of a card, for the card view of mklv-ui peek.
// The site fills in what it has. An empty field shows nothing.
type Card struct {
	// ID is the gallery card ID, such as "troll-brobnar". The title works
	// too: the gallery finds a card by its title.
	ID string
	// Title is the card name.
	Title string
	// Image is the URL of the card image.
	Image string
	// House, Type and Rarity are display names, such as "Star Alliance".
	House  string
	Type   string
	Rarity string
	// HouseIcon is an optional URL of the house icon.
	HouseIcon string
	// Maverick and Legacy mark a copy in a deck: the line shows them with
	// their marks.
	Maverick bool
	Legacy   bool
	// Power, Armor and Aember are the numbers as printed. An empty value
	// is not shown.
	Power  string
	Armor  string
	Aember string
	// Traits are the traits, such as "Giant".
	Traits []string
	// Text is the card text. A new line starts a paragraph.
	Text string
	// Flavor is the flavor text.
	Flavor string
	// Notes are short facts about how the card appears in decks, such as
	// "Always a Maverick".
	Notes []string
	// Sets are the sets that print the card.
	Sets []Set
	// Related are the threads of related cards, such as an evil twin.
	Related []Thread
}

// Set is one set of the Sets section.
type Set struct {
	Name string
	// Icon is an optional URL of the set icon.
	Icon string
	// Mask draws the icon in the text color.
	Mask bool
}

// Thread is one thread of related cards: a label, such as "Evil twin", and
// the cards. Each card links to its gallery page.
type Thread struct {
	Label string
	Cards []CardRef
}

// CardRef names another card: the gallery card ID and the title.
type CardRef struct {
	ID    string
	Title string
}

// Section is one part of the card view under the name. A site turns on the
// sections it wants. The gallery has more sections of its own (the sets,
// the All Sets view, the filter buttons, the related cards): it adds them
// as components to the peek.View.
type Section uint

// The sections, in the order of the card view.
const (
	// SectionLine is the line under the name: the house, the type and the
	// rarity.
	SectionLine Section = 1 << iota
	// SectionStats are the power, the armor and the Æmber.
	SectionStats
	// SectionTraits are the traits.
	SectionTraits
	// SectionText is the card text.
	SectionText
	// SectionFlavor is the flavor text.
	SectionFlavor
	// SectionGallery is the link to the card page in the gallery.
	SectionGallery
	// SectionNotes are the notes, after the traits.
	SectionNotes
	// SectionSets are the sets, after the flavor text. The hover peek
	// hides them (peek.More).
	SectionSets
	// SectionRelated are the related cards, after the sets. The hover peek
	// hides them (peek.More).
	SectionRelated
)

// Compact is the card view of a site that only shows a card: the image, the
// name, the line and the gallery link.
const Compact = SectionLine | SectionGallery

// Full is every section of Card.
const Full = SectionLine | SectionStats | SectionTraits | SectionNotes | SectionText |
	SectionFlavor | SectionSets | SectionRelated | SectionGallery

// sectionNames are the names of the sections in a peek URL.
var sectionNames = []struct {
	s    Section
	name string
}{
	{SectionLine, "line"},
	{SectionStats, "stats"},
	{SectionTraits, "traits"},
	{SectionText, "text"},
	{SectionFlavor, "flavor"},
	{SectionGallery, "gallery"},
	{SectionNotes, "notes"},
	{SectionSets, "sets"},
	{SectionRelated, "related"},
}

// String returns the section names, comma separated, such as
// "line,gallery".
func (s Section) String() string {
	var names []string

	for _, n := range sectionNames {
		if s&n.s != 0 {
			names = append(names, n.name)
		}
	}

	return strings.Join(names, ",")
}

// ParseSections reads the String form. It skips an unknown name.
func ParseSections(v string) Section {
	var s Section

	for name := range strings.SplitSeq(v, ",") {
		for _, n := range sectionNames {
			if strings.TrimSpace(name) == n.name {
				s |= n.s
			}
		}
	}

	return s
}

// GalleryLabel is the text of the link to the gallery card page.
const GalleryLabel = "Open in the card gallery"

// GalleryCardURL is the card page of a card ID or title in the gallery.
func GalleryCardURL(idOrTitle string) string {
	return galleryOrigin() + "/card/" + url.PathEscape(idOrTitle)
}

// PeekURL is the card view of a card ID or title as an HTML fragment from
// the gallery, with the sections s. A trigger on another site uses it in
// data-mk-peek when the site has no card data of its own.
func PeekURL(idOrTitle string, s Section) string {
	u := galleryOrigin() + "/peek/" + url.PathEscape(idOrTitle)
	if s != 0 {
		u += "?s=" + url.QueryEscape(s.String())
	}

	return u
}

func galleryOrigin() string {
	app, _ := AppByID(Gallery)

	return app.Origin()
}

// View returns the card view of c with the sections s.
func (c Card) View(s Section) peek.View {
	v := peek.View{Title: c.Title, Image: peek.Image{URL: c.Image}}

	if s&SectionLine != 0 {
		var chips []peek.Chip
		if c.House != "" {
			chips = append(chips, peek.Chip{Text: c.House, Icon: c.HouseIcon})
		}

		if c.Type != "" {
			chips = append(chips, peek.Chip{Text: c.Type, Icon: TypeIcon(c.Type), Mask: true})
		}

		if c.Rarity != "" {
			chips = append(chips, peek.Chip{Text: c.Rarity, Icon: RarityIcon(c.Rarity), Mask: true})
		}

		if c.Maverick {
			chips = append(
				chips,
				peek.Chip{Text: "Maverick", Icon: MarkIcon("maverick"), Mask: true},
			)
		}

		if c.Legacy {
			chips = append(chips, peek.Chip{Text: "Legacy", Icon: MarkIcon("legacy"), Mask: true})
		}

		v.Sections = append(v.Sections, peek.Line(chips))
	}

	var facts []peek.Fact

	if s&SectionStats != 0 {
		for _, f := range []peek.Fact{
			{Label: "Power", Value: c.Power, Class: ClassStat},
			{Label: "Armor", Value: c.Armor, Class: ClassStat},
			{Label: "Æmber", Value: c.Aember, Class: ClassStat},
		} {
			if f.Value != "" {
				facts = append(facts, f)
			}
		}
	}

	if s&SectionTraits != 0 && len(c.Traits) > 0 {
		facts = append(facts, peek.Fact{
			Label: "Traits",
			Value: traitList(c.Traits),
			Class: ClassCardFont,
		})
	}

	if s&SectionNotes != 0 && len(c.Notes) > 0 {
		facts = append(facts, peek.Fact{Label: "Notes", Value: strings.Join(c.Notes, " · ")})
	}

	if len(facts) > 0 {
		v.Sections = append(v.Sections, peek.Facts(facts))
	}

	if s&SectionText != 0 {
		v.Sections = append(v.Sections, peek.Text(paragraphs(c.Text)))
	}

	if s&SectionFlavor != 0 && c.Flavor != "" {
		v.Sections = append(v.Sections, peek.Flavor(c.Flavor))
	}

	if more := c.more(s); len(more) > 0 {
		v.Sections = append(v.Sections, peek.More(more...))
	}

	if s&SectionGallery != 0 && c.ID != "" {
		v.Sections = append(
			v.Sections,
			peek.Links([]peek.Link{{URL: GalleryCardURL(c.ID), Label: GalleryLabel, NewTab: true}}),
		)
	}

	return v
}

// more returns the sections that only the dialog shows: the sets and the
// related cards.
func (c Card) more(s Section) []templ.Component {
	var out []templ.Component

	if s&SectionSets != 0 && len(c.Sets) > 0 {
		chips := make([]peek.Chip, len(c.Sets))
		for i, st := range c.Sets {
			chips[i] = peek.Chip{Text: st.Name, Icon: st.Icon, Mask: st.Mask}
		}

		label := "Sets"
		if len(c.Sets) == 1 {
			label = "Set"
		}

		out = append(out, peek.Heading(label, false), peek.Line(chips))
	}

	if s&SectionRelated != 0 {
		for _, t := range c.Related {
			if len(t.Cards) == 0 {
				continue
			}

			links := make([]peek.Link, len(t.Cards))
			for i, r := range t.Cards {
				links[i] = peek.Link{URL: GalleryCardURL(r.ID), Label: r.Title, NewTab: true}
			}

			out = append(out, peek.Heading(t.Label, false), peek.Links(links))
		}
	}

	return out
}

// Template is the card view of c in a template with the element ID id, for
// a trigger with data-mk-peek="#<id>".
func (c Card) Template(id string, s Section) templ.Component {
	return peek.Template(id, c.View(s))
}

// traitList writes the traits as the card prints them: "Giant • Knight".
func traitList(ts []string) string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = titleCase(t)
	}

	return strings.Join(out, " • ")
}

// titleCase starts each word of a lowercase trait with a capital letter.
func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		words[i] = strings.ToUpper(string(r[:1])) + string(r[1:])
	}

	return strings.Join(words, " ")
}

// paragraphs splits a card text at its line breaks.
func paragraphs(text string) []string {
	var out []string

	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}

	return out
}

// IconBase is where keyforge-data publishes the shared icons
// (keyforge-data ADR 0010). The rarity, type and mark icons are SVGs in
// currentColor, for a mask.
const IconBase = PublicBucket + "images/icons/"

// The icons that keyforge-data publishes for the card types, the rarities
// and the deck marks, by their slug.
var (
	typeIcons = iconSet(
		"action",
		"artifact",
		"creature",
		"upgrade",
		"tokencreature",
		"archonpower",
		"prophecy",
		"tide",
	)
	rarityIcons = iconSet("common", "uncommon", "rare", "special", "anomaly", "eviltwin")
	markIcons   = iconSet("maverick", "legacy", "revenant", "skybeast")
)

func iconSet(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}

	return m
}

// iconSlug is a type or a rarity name as an icon name: "Token Creature" is
// "tokencreature".
func iconSlug(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(name), " ", ""), "-", "")
}

// TypeIcon is the icon URL of a card type, such as "Creature", or "".
func TypeIcon(name string) string { return icon("type", typeIcons, name) }

// RarityIcon is the icon URL of a rarity, such as "Rare", or "".
func RarityIcon(name string) string { return icon("rarity", rarityIcons, name) }

// MarkIcon is the icon URL of a deck mark, such as "maverick", or "".
func MarkIcon(name string) string { return icon("mark", markIcons, name) }

func icon(group string, known map[string]bool, name string) string {
	s := iconSlug(name)
	if !known[s] {
		return ""
	}

	return IconBase + group + "/" + s + ".svg"
}

// The CSS classes of font/card.css. A site puts them on an element to show
// its text in a font of the printed cards.
const (
	// ClassStat shows the power, the armor and the Æmber in Bombardier.
	ClassStat = "kf-stat"
	// ClassCardFont shows the type and the traits in Ropa Sans.
	ClassCardFont = "kf-card-font"
)
