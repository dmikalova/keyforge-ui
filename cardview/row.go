package cardview

import "strings"

// Row is one card copy in a row of a deck: the deck page, the deck search
// tile and the deck list image. Its icons follow one rule everywhere.
type Row struct {
	// Rarity is the printed rarity, such as "Rare", "Special" or "Token
	// Creature".
	Rarity string
	// Type is the card type key or name, such as "creature".
	Type string
	// Group is the keyforge-data group of the card, such as "prophecy" or
	// "skybeast". The deck house of a reference card is its group too.
	Group   string
	Anomaly bool
}

// LeadIcon returns the icon at the start of the row, in the place of the
// rarity, or the zero Icon. An anomaly copy shows the anomaly icon, a
// token creature the token creature icon, and a special skybeast or
// revenant the rarity of its kind, as on Master Vault. A reference card
// has none: all are special, and its type icon tells its kind.
func (r Row) LeadIcon() Icon {
	if ReferenceType(r.Group) != "" {
		return Icon{}
	}

	if r.Anomaly {
		return RarityIcon("Anomaly")
	}

	rarity := strings.ToLower(r.Rarity)

	switch g := strings.ToLower(r.Group); {
	case (g == "skybeast" || g == "revenant") && rarity == "special":
		return RarityIcon(strings.ToUpper(g[:1]) + g[1:])
	case rarity == "fixed" || rarity == "variant":
		return RarityIcon("Special")
	}

	return RarityIcon(r.Rarity)
}

// TypeIcon returns the type icon of the row, or the zero Icon. A reference
// card shows the icon of its kind, such as the prophecy icon.
func (r Row) TypeIcon() Icon {
	if t := ReferenceType(r.Group); t != "" {
		return TypeIcon(t, t)
	}

	return TypeIcon(r.Type, r.Type)
}
