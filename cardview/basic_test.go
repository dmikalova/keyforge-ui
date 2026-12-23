package cardview_test

import (
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/peek"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/cardview"
)

// TestBasicCard checks the standard card view of the plain fields of a
// card: the facts with their icons, the stats, the text and the gallery
// link.
func TestBasicCard(t *testing.T) {
	t.Parallel()

	b := cardview.Basic{
		ID:     "Troll",
		Title:  "Troll",
		Image:  "https://img.example/troll.webp",
		House:  "Star Alliance",
		Type:   "Creature",
		Rarity: "Rare",
		Traits: []string{"giant", "space troll"},
		Power:  "8",
		Aember: "1",
		Text:   "After Reap: Troll heals 3 damage.\nElusive.",
		Flavor: "Don’t feed it.",
		Artist: "Timur",
	}

	html := render(t, peek.Card(b.Card().View(cardview.Standard())))
	for _, want := range []string{
		`<h2 class="mk-card-title"><a href="https://gallery.keyforge.cards/card/Troll" target="_blank" rel="noopener">Troll<svg class="mk-icon mk-card-ext"`,
		`<img src="https://img.example/troll.webp"`,
		kfui.Icon("house-circle/staralliance.webp"),
		kfui.Icon("type/creature.svg"),
		kfui.Icon("rarity/rare.svg"),
		`> Giant</span>`,
		`> Space Troll</span>`,
		`<span class="kf-cv-badge kf-cv-power">8</span>`,
		`<span class="kf-cv-badge kf-cv-armor">0</span>`,
		`<dt>Æmber</dt>`,
		`<strong>After Reap:</strong>`,
		`<p class="kf-cv-flavor"> Don’t feed it.</p>`,
		`<dt class="kf-cv-artist">Artist</dt>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}

	if strings.Contains(html, "kf-cv-sets") {
		t.Errorf("the standard view has a set list:\n%s", html)
	}
}

// TestBasicCardEmpty checks that empty fields show nothing.
func TestBasicCardEmpty(t *testing.T) {
	t.Parallel()

	html := render(
		t,
		peek.Card(cardview.Basic{Title: "X", Aember: "0"}.Card().View(cardview.Standard())),
	)
	for _, notWant := range []string{"<dt>", "kf-cv-text", "<a href"} {
		if strings.Contains(html, notWant) {
			t.Errorf("an empty card has %s:\n%s", notWant, html)
		}
	}
}

// TestTypeValue checks that a reference card shows the kind of its group,
// with its icon.
func TestTypeValue(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		typ, group, label, want, icon string
	}{
		{"reference", "prophecy", "Reference", "Prophecy", "type/prophecy.svg"},
		{"reference", "thetide", "Reference", "Tide", "type/tide.svg"},
		{"reference", "archonpower", "Reference", "Archon Power", "type/archonpower.svg"},
		{"reference", "reference", "Reference", "Reference", "house/reference.svg"},
		{"creature", "", "Creature", "Creature", "type/creature.svg"},
		{"The Tide", "", "The Tide", "The Tide", "type/tide.svg"},
	} {
		v := cardview.TypeValue(c.typ, c.group, c.label)
		if v.Value != c.want || v.Icon.URL != kfui.Icon(c.icon) || !v.Icon.Mask {
			t.Errorf("TypeValue(%q, %q) = %+v, want %s with %s", c.typ, c.group, v, c.want, c.icon)
		}
	}

	if got := cardview.ReferenceType("Prophecy"); got != "Prophecy" {
		t.Errorf("ReferenceType(Prophecy) = %q", got)
	}
}
