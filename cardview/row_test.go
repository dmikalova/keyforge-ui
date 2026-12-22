package cardview_test

import (
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/cardview"
)

// TestRowIcons checks the lead and type icons of deck rows: the one rule
// of the deck page, the deck tile and the deck list image.
func TestRowIcons(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		row        cardview.Row
		lead, kind string
	}{
		{
			"plain",
			cardview.Row{Rarity: "Rare", Type: "creature"},
			"rarity/rare.svg",
			"type/creature.svg",
		},
		{
			"token", cardview.Row{Rarity: "Token Creature", Type: "Creature"},
			"type/tokencreature.svg", "type/creature.svg",
		},
		{
			"token type", cardview.Row{Type: "Token Creature"},
			"type/tokencreature.svg", "type/creature.svg",
		},
		{
			"prophecy", cardview.Row{Rarity: "Special", Type: "reference", Group: "prophecy"},
			"", "type/prophecy.svg",
		},
		{
			"tide", cardview.Row{Rarity: "Special", Type: "reference", Group: "thetide"},
			"", "type/tide.svg",
		},
		{
			"anomaly", cardview.Row{Rarity: "Rare", Type: "action", Anomaly: true},
			"rarity/anomaly.svg", "type/action.svg",
		},
		{
			"skybeast", cardview.Row{Rarity: "Special", Type: "creature", Group: "skybeast"},
			"rarity/skybeast.svg", "type/creature.svg",
		},
		{
			"variant",
			cardview.Row{Rarity: "Variant", Type: "artifact"},
			"rarity/special.svg",
			"type/artifact.svg",
		},
		{
			"evil twin",
			cardview.Row{Rarity: "Evil Twin", Type: "creature"},
			"rarity/eviltwin.svg",
			"type/creature.svg",
		},
		{"none", cardview.Row{}, "", ""},
	}

	for _, c := range cases {
		lead, kind := c.row.LeadIcon().URL, c.row.TypeIcon().URL
		if lead != c.lead && (c.lead == "" || lead != kfui.Icon(c.lead)) {
			t.Errorf("%s: lead %q, want %q", c.name, lead, c.lead)
		}

		if kind != c.kind && (c.kind == "" || kind != kfui.Icon(c.kind)) {
			t.Errorf("%s: type %q, want %q", c.name, kind, c.kind)
		}
	}
}
