package cardview

import "strings"

// Standard returns the options of the standard card view of the
// keyforge.cards sites, as the deck pages show it: the title links to the
// gallery card page in a new tab, and the view has no set list. The gallery
// peek fragment (kfui.PeekURL) has this view too.
func Standard() Options {
	return Options{GalleryTitle: true, HideSets: true}
}

// Basic are the plain fields of a card, for a site that has no card data
// of keyforge-data. Card makes the card view of them. An empty field shows
// nothing.
type Basic struct {
	// ID is the gallery card ID. The title works too: the gallery finds a
	// card by its title.
	ID    string
	Title string
	// Image is the URL of the card image.
	Image string
	// House, Type and Rarity are display names, such as "Star Alliance".
	// The view shows the icon of each.
	House  string
	Type   string
	Rarity string
	// Traits are the traits, such as "giant". The view starts each word
	// with a capital letter.
	Traits []string
	// Power, Armor and Aember are the numbers as printed. The view shows
	// the armor only with the power, and the Æmber only if it is not 0.
	Power  string
	Armor  string
	Aember string
	// Text is the card text. A new line starts a paragraph.
	Text string
	// Flavor is the flavor text.
	Flavor string
	// Artist is the artist of the image.
	Artist string
	// Notes are short facts about the card, such as "Always a Maverick".
	Notes []string
}

// Card returns the card view of b, with the one printing of b shown.
func (b Basic) Card() Card {
	c := Card{
		ID:    b.ID,
		Title: b.Title,
		Image: b.Image,
		Notes: b.Notes,
		Prints: []Print{{
			Text:   TextLines(b.Text, nil, b.ID),
			Flavor: FlavorLines(b.Flavor, nil, b.ID),
			Artist: Value{Value: b.Artist},
		}},
	}

	if b.House != "" {
		c.House = Value{Value: b.House, Icon: HouseIcon(slug(b.House), b.House)}
	}

	if b.Type != "" {
		c.Type = Value{Value: b.Type, Icon: TypeIcon(b.Type, b.Type)}
	}

	if b.Rarity != "" {
		c.Rarities = []Value{{Value: b.Rarity, Icon: RarityIcon(b.Rarity)}}
	}

	for _, t := range b.Traits {
		c.Traits = append(c.Traits, Value{Value: titleWords(t)})
	}

	if b.Power != "" {
		c.Stats = append(c.Stats, Value{Label: "Power", Value: b.Power, Badge: "power"})

		armor := b.Armor
		if armor == "" {
			armor = "0"
		}

		c.Stats = append(c.Stats, Value{Label: "Armor", Value: armor, Badge: "armor"})
	}

	if b.Aember != "" && b.Aember != "0" {
		c.Stats = append(c.Stats, Value{Label: "Æmber", Value: b.Aember, Icon: StatIcon("Æmber")})
	}

	return c
}

// slug is a house name as an icon slug: "Star Alliance" is "staralliance".
func slug(name string) string {
	return strings.NewReplacer(" ", "", "-", "", "'", "", "’", "").Replace(strings.ToLower(name))
}

// titleWords starts each word of a lowercase trait with a capital letter.
func titleWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		words[i] = strings.ToUpper(string(r[:1])) + string(r[1:])
	}

	return strings.Join(words, " ")
}
