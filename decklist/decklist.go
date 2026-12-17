// Package decklist draws the deck list image of a KeyForge deck: the deck
// name in a banner, its accolades, a QR code to the deck page, one column
// for each house with its cards, and under a rule the token creature, the
// cards outside the houses, the packets and the "Enhanced" mark.
//
// The layout is the community deck list card: 3 columns of 12 rows. A row
// has the rarity, the collector number, the card type and the name. A
// maverick, legacy, anomaly or enhanced copy has a blue name and a mark,
// and its bonus icons show at the end of the row.
//
// One layout draws at any size of the 1200×860 shape (a card on its side):
// OG for the tests, and Print for the link preview, the download and the
// deck page (JPEG). The icons come from the public bucket
// (keyforge-data ADR 0010) through a Source, and an Icons cache keeps them
// in the process.
package decklist

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/dmikalova/mklv-ui/preview"

	"github.com/dmikalova/keyforge-ui/cardview"
)

// layoutVersion changes when the drawing changes, so a versioned image URL
// changes with it.
const layoutVersion = "22"

// DeckBase is the URL of a deck page without the deck ID. The QR code
// links to it.
const DeckBase = "https://decks.keyforge.cards/d/"

// The sizes of the image. All have the shape of a card on its side
// (88:63). Discord shows a link preview at its own shape. X and Facebook
// crop it to about 1.91:1.
var (
	// OG is the base size of the layout.
	OG = preview.Size{W: 1200, H: 860}
	// Print is the size of the JPEG, at twice OG.
	Print = preview.Size{W: 2400, H: 1720}
	// Tile is the size of the image in the random tile of the landing page
	// (kfpreview.Picture): a little larger than the tile art, so it scales
	// down.
	Tile = preview.Size{W: 800, H: 573}
)

// Deck is what the image shows.
type Deck struct {
	// ID is the Master Vault deck ID. The QR code links to its deck page.
	ID   string
	Name string
	Set  Set
	// Houses are the 3 houses of the deck in the order to show, each with
	// its cards in the order to show.
	Houses []House
	// Token is the token creature of the deck, or nil.
	Token *Card
	// Extras are the cards of the deck outside its houses: the prophecies,
	// the archon power and the tide. A compact row above the bottom bar
	// shows them. Their Group picks the type icon: prophecy, archonpower,
	// thetide.
	Extras []Card
	// Packets are the Menagerie packets of the deck. The bottom bar shows
	// them in the middle.
	Packets []Packet
	// Accolades are the Master Vault accolades of the deck. Their badges
	// show between the name plate and the QR code.
	Accolades []Accolade
}

// Packet is one Menagerie packet of a deck.
type Packet struct {
	Name string
}

// Set is the set of a deck.
type Set struct {
	// Slug is the set slug of the dataset, such as "worldscollide".
	Slug string
	Name string
}

// House is one house of a deck with its cards.
type House struct {
	// Slug is the house slug, such as "staralliance".
	Slug  string
	Name  string
	Cards []Card
}

// Card is one card copy of a deck.
type Card struct {
	// Number is the collector number as printed, such as "072" or "S01".
	Number string
	Title  string
	// Rarity is the printed rarity, such as common, special or token
	// creature. The row rule of the deck page (cardview.Row) picks the icon.
	Rarity string
	// Type is the card type: creature, action, artifact, upgrade, or
	// reference.
	Type string
	// Group is the keyforge-data group of the card, such as "prophecy" or
	// "skybeast". It picks the type icon of a reference card and the rarity
	// icon of a skybeast or a revenant.
	Group    string
	Maverick bool
	Legacy   bool
	// Unique is the only copy of its card, printed house and bonus icons
	// in the deck catalog. The tag keeps the version of the other decks.
	Unique   bool `json:",omitempty"`
	Anomaly  bool
	Enhanced bool
	// Bonus are the bonus icons of the copy, one entry per icon: aember,
	// capture, damage, draw, discard, or a house slug.
	Bonus []string
}

// URL returns the deck page that the QR code links to.
func (d Deck) URL() string { return DeckBase + d.ID }

// Enhanced reports whether a card of the deck is enhanced.
func (d Deck) Enhanced() bool {
	for _, h := range d.Houses {
		for _, c := range h.Cards {
			if c.Enhanced || len(c.Bonus) > 0 {
				return true
			}
		}
	}

	return false
}

// Version returns a short hash of the deck and the layout. Put it in the
// image URL: it changes when the image changes.
func (d Deck) Version() string {
	b, err := json.Marshal(d)
	if err != nil {
		// A Deck has only strings, bools and slices, so Marshal never fails.
		b = []byte(d.ID)
	}

	sum := sha256.Sum256(
		append(
			append(make([]byte, 0, len(layoutVersion+"\n")+len(b)), layoutVersion+"\n"...),
			b...),
	)

	return hex.EncodeToString(sum[:5])
}

// row returns the icon rule input of c.
func (c Card) row() cardview.Row {
	return cardview.Row{Rarity: c.Rarity, Type: c.Type, Group: c.Group, Anomaly: c.Anomaly}
}

// highlight reports whether the name of c shows in blue: a maverick,
// legacy, anomaly or enhanced copy.
func (c Card) highlight() bool {
	return c.Maverick || c.Legacy || c.Anomaly || c.Enhanced || len(c.Bonus) > 0
}
