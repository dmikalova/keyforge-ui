package kfui_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/peek"

	kfui "github.com/dmikalova/keyforge-ui"
)

func renderView(t *testing.T, v peek.View) string {
	t.Helper()

	return renderComponent(t, peek.Card(v))
}

func renderComponent(t *testing.T, c templ.Component) string {
	t.Helper()

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

var troll = kfui.Card{
	ID:        "troll-brobnar",
	Title:     "Troll",
	Image:     "https://img.example/troll.webp",
	House:     "Brobnar",
	HouseIcon: "https://img.example/brobnar.webp",
	Type:      "Creature",
	Rarity:    "Rare",
	Power:     "8",
	Armor:     "0",
	Traits:    []string{"giant", "æmber troll"},
	Text:      "Troll cannot reap.\n\nAction: Troll heals 3 damage.",
	Flavor:    "Big and green.",
	Notes:     []string{"Always a Maverick", "Always 2+ copies"},
	Sets: []kfui.Set{
		{Name: "Call of the Archons", Icon: "https://img.example/cota.svg", Mask: true},
		{Name: "Worlds Collide", Icon: "https://img.example/wc.webp"},
	},
	Related: []kfui.Thread{
		{Label: "Evil twin", Cards: []kfui.CardRef{{ID: "troll-et", Title: "Troll"}}},
		{Label: "Empty"},
	},
}

func TestCardViewSections(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		s       kfui.Section
		want    []string
		notWant []string
	}{
		{
			name: "image only",
			s:    0,
			want: []string{`alt="Troll"`, `<h2 class="mk-card-title">Troll</h2>`},
			notWant: []string{
				"mk-card-line",
				"mk-card-facts",
				"mk-card-text",
				"mk-card-flavor",
				"mk-card-links",
			},
		},
		{
			name: "compact",
			s:    kfui.Compact,
			want: []string{
				`<img class="mk-card-icon" src="https://img.example/brobnar.webp"`,
				`style="--mk-icon:url(https://storage.googleapis.com/mklv-keyforge-cards-public/images/icons/type/creature.svg);" aria-hidden="true"></span> Creature</span>`,
				`images/icons/rarity/rare.svg);" aria-hidden="true"></span> Rare</span>`,
				`<h2 class="mk-card-title"><a href="https://gallery.keyforge.cards/card/troll-brobnar" target="_blank" rel="noopener">Troll</a></h2>`,
			},
			notWant: []string{
				"mk-card-facts",
				"mk-card-text",
				"mk-card-flavor",
				"mk-card-more",
			},
		},
		{
			name: "full",
			s:    kfui.Full,
			want: []string{
				`<dt>Power</dt><dd class="kf-stat">8</dd><dt>Armor</dt><dd class="kf-stat">0</dd>`,
				`<dt>Traits</dt><dd class="kf-card-font">Giant • Æmber Troll</dd>`,
				`<dt>Notes</dt><dd>Always a Maverick · Always 2+ copies</dd>`,
				`<p>Troll cannot reap.</p><p>Action: Troll heals 3 damage.</p>`,
				`<p class="mk-card-flavor">Big and green.</p>`,
				`<div class="mk-card-more"><h3 class="mk-card-sub">Sets</h3>`,
				`style="--mk-icon:url(https://img.example/cota.svg);" aria-hidden="true"></span> Call of the Archons</span>`,
				`<img class="mk-card-icon" src="https://img.example/wc.webp"`,
				`<h3 class="mk-card-sub">Evil twin</h3>`,
				`href="https://gallery.keyforge.cards/card/troll-et" target="_blank" rel="noopener">Troll ↗</a>`,
			},
			notWant: []string{"Æmber</dt>", "Empty"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			html := renderView(t, troll.View(c.s))
			for _, w := range c.want {
				if !strings.Contains(html, w) {
					t.Errorf("no %s in\n%s", w, html)
				}
			}

			for _, w := range c.notWant {
				if strings.Contains(html, w) {
					t.Errorf("has %s in\n%s", w, html)
				}
			}
		})
	}
}

func TestCardWithoutID(t *testing.T) {
	t.Parallel()

	c := troll
	c.ID = ""

	if html := renderView(
		t,
		c.View(kfui.SectionGallery),
	); strings.Contains(
		html,
		`mk-card-title"><a`,
	) {
		t.Errorf("a card without an ID links to the gallery:\n%s", html)
	}
}

func TestCardOneSet(t *testing.T) {
	t.Parallel()

	c := troll
	c.Sets = c.Sets[:1]

	html := renderView(t, c.View(kfui.SectionSets))
	if !strings.Contains(html, `<h3 class="mk-card-sub">Set</h3>`) {
		t.Errorf("no Set heading in\n%s", html)
	}
}

func TestCardTemplate(t *testing.T) {
	t.Parallel()

	html := renderComponent(t, troll.Template("peek-1", kfui.Compact))
	if !strings.HasPrefix(html, `<template id="peek-1"><div class="mk-card">`) {
		t.Errorf("Template = %s", html)
	}
}

func TestSectionNames(t *testing.T) {
	t.Parallel()

	if got := kfui.Compact.String(); got != "line,gallery" {
		t.Errorf("Compact = %q", got)
	}

	if got := kfui.ParseSections(kfui.Full.String()); got != kfui.Full {
		t.Errorf("ParseSections(Full) = %v", got)
	}

	if got := kfui.ParseSections("text, nope,line"); got != kfui.SectionText|kfui.SectionLine {
		t.Errorf("ParseSections = %v", got)
	}
}

func TestGalleryURLs(t *testing.T) {
	t.Parallel()

	if got := kfui.GalleryCardURL(
		"Æmber Imp",
	); got != "https://gallery.keyforge.cards/card/%C3%86mber%20Imp" {
		t.Errorf("GalleryCardURL = %s", got)
	}

	if got := kfui.PeekURL(
		"alaka",
		kfui.Compact,
	); got != "https://gallery.keyforge.cards/peek/alaka?s=line%2Cgallery" {
		t.Errorf("PeekURL = %s", got)
	}

	if got := kfui.PeekURL("alaka", 0); got != "https://gallery.keyforge.cards/peek/alaka" {
		t.Errorf("PeekURL without sections = %s", got)
	}
}

func TestCardMarks(t *testing.T) {
	t.Parallel()

	c := troll
	c.Maverick = true
	c.Legacy = true

	html := renderView(t, c.View(kfui.SectionLine))
	for _, want := range []string{"icons/mark/maverick.svg", "> Maverick</span>", "icons/mark/legacy.svg", "> Legacy</span>"} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}
}

func TestIcons(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ got, want string }{
		{kfui.TypeIcon("Token Creature"), kfui.IconBase + "type/tokencreature.svg"},
		{kfui.TypeIcon("Archon Power"), kfui.IconBase + "type/archonpower.svg"},
		{kfui.RarityIcon("Evil Twin"), kfui.IconBase + "rarity/eviltwin.svg"},
		{kfui.RarityIcon("FIXED"), ""},
		{kfui.RarityIcon("Skybeast"), kfui.IconBase + "rarity/skybeast.svg"},
		{kfui.RarityIcon("Revenant"), kfui.IconBase + "rarity/revenant.svg"},
		{kfui.MarkIcon("revenant"), kfui.IconBase + "mark/revenant.svg"},
	} {
		if c.got != c.want {
			t.Errorf("icon %q, want %q", c.got, c.want)
		}
	}
}
