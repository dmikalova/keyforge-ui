// Package cardview is the card view of the keyforge.cards sites: the image
// of one printing and every field of the card. Every site shows it. A site
// fills in a Card, or a Basic for the plain fields of a card, and gives
// the Options. Standard are the options of the standard view: the deck
// pages, the gallery peek fragment and the games show it. The gallery card
// page has options of its own: it makes each value a filter button.
//
// The view is a mklv-ui peek.View. The style sheet is kfui.CardViewCSS.
package cardview

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/peek"

	kfui "github.com/dmikalova/keyforge-ui"
)

// Card is the card view of one card. An empty field shows nothing.
type Card struct {
	// ID is the gallery card ID, such as "troll-brobnar".
	ID    string
	Title string
	// CodexTitle is the English name of the card, for the link to the Codex, which
	// has English names only. Empty means Title.
	CodexTitle string
	// Image is the URL of the image of the view. Empty shows the image of
	// the shown printing.
	Image string
	// House, Type and the other values are rows of the facts list. A site
	// can make each value a button (Options.Value).
	House  Value
	Type   Value
	Traits []Value
	// Counters are the counter types that the card text names, such as
	// "Doom".
	Counters []Value
	// Rarities are the distinct rarities of the printings, oldest first.
	Rarities []Value
	// Copy are the marks of one copy of the card in a deck, such as
	// Maverick and Legacy.
	Copy []Value
	// Stats are the power, armor and Æmber values of the card. Each has
	// its Label.
	Stats     []Value
	Keywords  []Value
	Abilities []Value
	Enhance   []Value
	Flags     []Value
	// Notes are short facts about how the card appears in decks, such as
	// "Always 3+ copies".
	Notes []string
	// Packets are the Menagerie packets that the card is a part of. Each
	// one is a section after the related cards, as they are.
	Packets []Packet
	// Prints are the printings: the set, the number, the image and the
	// text of each one.
	Prints []Print
	// Print is the index of the shown printing in Prints.
	Print int
	// Related are the threads of related cards.
	Related []Thread
	// Rulings are the published rulings of the card: the FAQ, the official
	// FFG rulings and the community commentary, in that order.
	Rulings []Ruling
}

// Ruling is one published ruling of a card, as plain text.
type Ruling struct {
	// Kind is "faq", "ruling" or "commentary", as the rulings feed has it.
	Kind string
	// Question is empty for commentary.
	Question string
	Answer   string
	// Date and Source are optional. Sources, if set, are the sources with
	// their links, and the view shows them in place of Source.
	Date    string
	Source  string
	Sources []Link
	// Mentions are the cards that the text names, as the rulings feed has
	// them. Their names link to the cards.
	Mentions []Mention
}

// QuestionParts is the question with the names of the cards as links. self
// is the card of the view: its own name is not a link.
func (r Ruling) QuestionParts(self string) []TextPart {
	return LinkParts([]TextPart{{Text: r.Question}}, r.Mentions, self)
}

// AnswerParts is the answer with the names of the cards as links.
func (r Ruling) AnswerParts(self string) []TextPart {
	return LinkParts([]TextPart{{Text: r.Answer}}, r.Mentions, self)
}

// KindLabel is the name of the kind of the ruling for people.
func (r Ruling) KindLabel() string {
	switch r.Kind {
	case "faq":
		return "FAQ"
	case "ruling":
		return "FFG ruling"
	case "commentary":
		return "Commentary"
	}

	return r.Kind
}

// Link is a title with an optional URL.
type Link struct {
	Title string
	URL   string
}

// sources are the sources of the ruling: Sources, or else Source as one
// source without a link.
func (r Ruling) sources() []Link {
	if len(r.Sources) > 0 {
		return r.Sources
	}

	if r.Source != "" {
		return []Link{{Title: r.Source}}
	}

	return nil
}

// Value is one value of the facts list.
type Value struct {
	// Label is the row label of a stat, such as "Power".
	Label string
	Value string
	Icon  Icon
	// Badge shows the value on the badge of the card frame: "power" or
	// "armor". It is empty for the other values.
	Badge string
	// Term is the search term of the value in the gallery, such as
	// "house:brobnar". The view does not show it. A site hook can use it.
	Term string
	// Href is a page of the value, such as the gallery page /house/dis, or
	// empty. The view does not show it. A site hook can use it.
	Href string
	// Repeat shows the icon this many times in place of the text, as the
	// bonus icons of an Enhance row. Value is then the hover text and the
	// accessible label, such as "2 Capture".
	Repeat int
}

// Packet is one Menagerie packet: a section with the name as its heading,
// the description, and the other cards of the packet as related cards.
type Packet struct {
	Name        string
	Description string
	// Cards are the other cards of the packet.
	Cards []Ref
}

// Print is one printing of the card.
type Print struct {
	// Index is the place of the printing in Card.Prints.
	Index int
	// Label is the set code and the number: "WoE #193".
	Label string
	// Full is the full set name and the number: "Winds of Exchange #193".
	Full string
	// Name is the tooltip of the printing: Full, and the house or the art
	// of a printing that differs.
	Name    string
	SetIcon Icon
	Image   string
	// Text is the card text of the printing, one line in each element.
	Text [][]TextPart
	// Flavor is the flavor text, one line in each element.
	Flavor [][]TextPart
	// After is a second text box under the card text, one line in each
	// element, such as the skip ability of a Community card.
	After [][]TextPart
	// Rarity is the rarity of the printing, or an empty value. When a
	// printing has one, the facts show it in the place of Card.Rarities: an
	// anomaly reprint is common, and the anomaly printing is not.
	Rarity Value
	// Artist is the artist of the printing, or an empty value.
	Artist Value
	// Architect is the backer of Architects of the Crucible behind the
	// printing: a name, "Anonymous" or "Unknown". It is an empty value for
	// a printing without one.
	Architect Value
	// Errors are the Master Vault data errors of the printing, such as
	// "Blank art box".
	Errors []string
	// Set is the set of the printing as a value, for a site hook
	// (Options.SetEnd).
	Set Value
	// HouseIcon is the house of a printing in another house than the card,
	// or the zero Icon. Only the house buttons of a shared row show it.
	HouseIcon Icon
	// Changed reports whether the printing has its own text.
	Changed bool
	// ArtFrom is the set code of the printing whose image a maverick
	// printing shows, or "".
	ArtFrom string
	// Diff is the text of the printing with the words that differ from the
	// card text marked, for a side-by-side view of a site.
	Diff [][]TextPart
}

// Thread is one thread of related cards, such as "Evil twin".
type Thread struct {
	Label string
	Cards []Ref
}

// Ref is a related card: the gallery card ID, the title and the URL of a
// thumbnail, or "".
type Ref struct {
	ID    string
	Title string
	Image string
}

// Options are the parts of the card view that differ by site.
type Options struct {
	// H1 makes the card name the heading of the page.
	H1 bool
	// Close shows the close button of the view.
	Close bool
	// ImageID is the element ID of the image, or "".
	ImageID string
	// GalleryTitle makes the title a link to the gallery card page, in a
	// new tab.
	GalleryTitle bool
	// AllPrints puts the text, the artist and the errors of each printing
	// in the view, hidden but for the shown one, and makes each set row a
	// button that shows its printing (a script of the site does that).
	// Without it, the view has the shown printing only, and each set row
	// links to its printing on the gallery, in a new tab.
	AllPrints bool
	// Value makes the element of a value from its label, such as a filter
	// button. Nil shows the label as text.
	Value func(v Value, label templ.Component) templ.Component
	// CardLink gives the attributes of a link to another card, with the
	// href: a card name in the text, and a related card. Nil links to the
	// gallery card page, in a new tab.
	CardLink func(id string) templ.Attributes
	// SetEnd is put at the end of each set row, such as a filter button.
	// Nil puts nothing.
	SetEnd func(p Print) templ.Component
	// SetsBefore is put before the heading of the set list, such as a
	// link to the decks with the card.
	SetsBefore templ.Component
	// SetsEnd are more rows at the end of the set list, each an <li>.
	SetsEnd templ.Component
	// SetsAfter is put after the set list.
	SetsAfter templ.Component
	// HideSets leaves out the set list and its house buttons.
	HideSets bool
}

// Current returns the shown printing.
func (c Card) Current() Print {
	if c.Print >= 0 && c.Print < len(c.Prints) {
		return c.Prints[c.Print]
	}

	return Print{}
}

// View returns the card view with the options o.
func (c Card) View(o Options) peek.View {
	v := peek.View{
		Title: c.Title,
		H1:    o.H1,
		Image: peek.Image{URL: c.image(), ID: o.ImageID},
		Close: o.Close,
		Sections: []templ.Component{
			facts(c, o),
			texts(c, o),
			peek.More(sets(c, o), related(c, o), packets(c, o)),
		},
	}

	if len(c.Rulings) > 0 {
		v.Below = []templ.Component{rulings(c, o)}
	}

	if o.GalleryTitle && c.ID != "" {
		v.TitleURL, v.TitleNewTab = kfui.GalleryCardURL(c.ID), true
	}

	return v
}

// Template is the card view in a template with the element ID id, for a
// trigger with data-mk-peek="#<id>".
func (c Card) Template(id string, o Options) templ.Component {
	return peek.Template(id, c.View(o))
}

// prints are the printings that the view shows: every printing with
// AllPrints, else the shown one.
func (c Card) prints(o Options) []Print {
	if o.AllPrints {
		return c.Prints
	}

	if p := c.Current(); p.Label != "" || len(p.Text) > 0 || len(p.Flavor) > 0 ||
		p.Rarity.Value != "" || p.Artist.Value != "" || len(p.Errors) > 0 {
		return []Print{p}
	}

	return nil
}

// SetRow is one row of the set list.
type SetRow struct {
	// Main is the printing that the row shows: the shown printing if it is
	// in the row, or the first one.
	Main Print
	// Variants are the printings of the row in each house, when the row
	// has more than one. A house button switches to each.
	Variants []Print
	// Active reports whether the shown printing is in the row.
	Active bool
}

// SetRows groups the printings by set and number, in their order. The
// printings of one card in several houses of one set (Dark Æmber Vault)
// share a row.
func SetRows(prints []Print, shown int) []SetRow {
	var out []SetRow

	key := func(p *Print) string { return p.Set.Value + " " + p.Full }

	for i := range prints {
		p := &prints[i]

		if n := len(out); n > 0 && key(&out[n-1].Main) == key(p) {
			r := &out[n-1]
			if len(r.Variants) == 0 {
				r.Variants = append(r.Variants, r.Main)
			}

			r.Variants = append(r.Variants, *p)

			if p.Index == shown {
				r.Main, r.Active = *p, true
			}

			continue
		}

		out = append(out, SetRow{Main: *p, Active: p.Index == shown})
	}

	return out
}

// printURL is the gallery card page of a printing.
func printURL(id string, p Print) string {
	return kfui.GalleryCardURL(id) + "?p=" + strconv.Itoa(p.Index)
}

// cardLink is the attributes of a link to another card.
func (o Options) cardLink(id string) templ.Attributes {
	if o.CardLink != nil {
		return o.CardLink(id)
	}

	// A hover shows the card view of the gallery, and a click opens it.
	return templ.Attributes{
		"href":               kfui.GalleryCardURL(id),
		"target":             "_blank",
		"rel":                "noopener",
		"data-mk-peek":       kfui.PeekURL(id),
		"data-mk-peek-touch": "none",
	}
}

// plural returns one for a count of 1, else many.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}

func itoa(n int) string { return strconv.Itoa(n) }

// printRarities reports whether the printings have their own rarity.
func (c Card) printRarities() bool {
	return slices.ContainsFunc(c.Prints, func(p Print) bool { return p.Rarity.Value != "" })
}

// printAttrs are the attributes of the text, the artist and the errors of
// a printing: with AllPrints, the printing index, and hidden but for the
// shown printing.
func printAttrs(p Print, c Card, o Options) templ.Attributes {
	if !o.AllPrints {
		return nil
	}

	return templ.Attributes{"data-print": itoa(p.Index), "hidden": p.Index != c.Print}
}

// printClass is the class of a set row or a house button.
func printClass(variant, active bool) string {
	class := "kf-cv-print kf-cv-set-row"
	if variant {
		class = "kf-cv-print kf-cv-variant"
	}

	if active {
		class += " active"
	}

	return class
}

// printButton are the attributes of the button of a printing. A house
// button has the name of the printing as its label: it shows an icon only.
func printButton(p Print, variant, active bool) templ.Attributes {
	a := templ.Attributes{
		"class":        printClass(variant, active),
		"data-img":     p.Image,
		"data-print":   itoa(p.Index),
		"title":        p.Name,
		"aria-pressed": strconv.FormatBool(active),
	}
	if variant {
		a["aria-label"] = p.Name
	}

	if active {
		a["aria-current"] = "true"
	}

	return a
}

// printAnchor are the attributes of the link of a printing to the gallery.
func printAnchor(c Card, p Print, variant, active bool) templ.Attributes {
	a := templ.Attributes{
		"class":  printClass(variant, active),
		"href":   templ.SafeURL(printURL(c.ID, p)),
		"target": "_blank",
		"rel":    "noopener",
	}

	// A set row shows its name. A house button shows an icon only.
	if variant {
		a["aria-label"], a["title"] = p.Name, p.Name
	} else if p.Name != p.Full {
		a["title"] = p.Name
	}

	if active {
		a["aria-current"] = "true"
	}

	return a
}

// image is the image of the view: Image, or the image of the shown
// printing.
func (c Card) image() string {
	if c.Image != "" {
		return c.Image
	}

	return c.Current().Image
}

// orNop returns c, or a component that writes nothing if c is nil.
func orNop(c templ.Component) templ.Component {
	if c == nil {
		return templ.NopComponent
	}

	return c
}

// codexKinds is the order of the kinds of ruling in the Codex: a card has one
// record for each kind, and the records of the same name get the anchors
// "name", "name-2" and "name-3" in this order.
var codexKinds = []string{"faq", "ruling", "commentary"}

// CodexURL is the address of the record of a kind of ruling of a card in the
// Codex. The anchor of a record is the slug of its title, the name of the
// card, and a number after the first record of that name: the cards' records
// follow the order of codexKinds, for the kinds that the card has. A ruling
// that the Codex files under a rule heading has another record: the link then
// opens the Codex at a record of the card or at the top.
func (c Card) CodexURL(kind string) string {
	title := c.CodexTitle
	if title == "" {
		title = c.Title
	}

	var b strings.Builder

	for _, r := range strings.ToLower(title) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}

	n := 0

	for _, k := range codexKinds {
		if !slices.ContainsFunc(c.Rulings, func(r Ruling) bool { return r.Kind == k }) {
			continue
		}

		n++

		if k == kind {
			break
		}
	}

	if n > 1 {
		b.WriteString("-" + strconv.Itoa(n))
	}

	return "https://codex.keyforge.cards/#" + b.String()
}
