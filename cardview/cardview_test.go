package cardview_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/peek"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/cardview"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

func troll() cardview.Card {
	text := cardview.TextLines(
		"After Reap: Troll heals 3 damage. Play Ogre.",
		[]cardview.Mention{{ID: "ogre-brobnar", Title: "Ogre"}},
		"troll-brobnar",
	)
	printing := func(i int, set, label string) cardview.Print {
		return cardview.Print{
			Index: i, Label: label, Full: label, Name: label, Text: text,
			Image:   "https://img.example/" + set + ".webp",
			SetIcon: cardview.SetIcon(set, set),
			Set:     cardview.Value{Value: set, Term: "set:" + set},
			Artist:  cardview.Value{Value: "Timur"},
			Flavor:  cardview.FlavorLines("Don’t feed it.", nil, ""),
		}
	}

	return cardview.Card{
		ID:    "troll-brobnar",
		Title: "Troll",
		House: cardview.Value{
			Value: "Brobnar", Icon: cardview.HouseIcon("brobnar", "Brobnar"), Term: "house:brobnar",
		},
		Type: cardview.Value{
			Value: "Creature",
			Icon:  cardview.TypeIcon("creature", "Creature"),
		},
		Traits:   []cardview.Value{{Value: "Giant"}, {Value: "Troll"}},
		Rarities: []cardview.Value{{Value: "Common", Icon: cardview.RarityIcon("common")}},
		Stats: []cardview.Value{
			{Label: "Power", Value: "8", Badge: "power"},
			{Label: "Armor", Value: "0", Badge: "armor"},
		},
		Notes: []string{"Always 2+ copies"},
		Packets: []cardview.Packet{
			{Name: "Clocks", Description: "Clocks appear.", Cards: []cardview.Ref{
				{ID: "clock-logos", Title: "Clock", Image: "https://img.example/clock.webp"},
			}},
		},
		Prints: []cardview.Print{
			printing(0, "callofthearchons", "Call of the Archons #048"),
			printing(1, "discovery", "Discovery #051"),
		},
		Print: 1,
		Related: []cardview.Thread{{Label: "Evil twin", Cards: []cardview.Ref{
			{ID: "troll-et", Title: "Troll", Image: "https://img.example/et.webp"},
		}}},
	}
}

func TestViewLinksToTheGallery(t *testing.T) {
	t.Parallel()

	html := render(t, peek.Card(troll().View(cardview.Options{GalleryTitle: true})))

	for _, want := range []string{
		`<h2 class="mk-card-title"><a href="https://gallery.keyforge.cards/card/troll-brobnar" target="_blank" rel="noopener">Troll<svg class="mk-icon mk-card-ext"`,
		`<dt>House</dt><dd class="kf-cv-values"><span class="kf-cv-list"><span class="kf-cv-item"><span class="kf-cv-value"><img class="kf-cv-icon" src="https://storage.googleapis.com/mklv-keyforge-cards-public/images/icons/house-circle/brobnar.a3d2a7e97b.webp"`,
		`<dt>Type</dt><dd class="kf-cv-values kf-card-font">`,
		`<span class="kf-cv-item"><span class="kf-cv-value"> Giant</span></span><span class="kf-cv-item"><span class="kf-cv-value"> Troll</span></span>`,
		`<dt>Power</dt><dd class="kf-cv-values"><span class="kf-cv-list"><span class="kf-cv-item"><span class="kf-cv-value"><span class="kf-cv-badge kf-cv-power">8</span>`,
		`<dt class="kf-cv-artist">Artist</dt>`,
		`<strong>After Reap:</strong>`,
		`<img class="kf-cv-icon kf-cv-text-icon" src="https://storage.googleapis.com/mklv-keyforge-cards-public/images/icons/bonus/damage.dee6c61512.svg"`,
		`<a class="kf-cv-mention" data-mk-peek="https://gallery.keyforge.cards/peek/ogre-brobnar" data-mk-peek-touch="none" href="https://gallery.keyforge.cards/card/ogre-brobnar" rel="noopener" target="_blank">Ogre</a>`,
		`<p class="kf-cv-flavor"> Don’t feed it.</p>`,
		`<div class="mk-card-more"><h3 class="mk-card-sub">Sets</h3><ul class="kf-cv-sets">`,
		`<a aria-current="true" class="kf-cv-print kf-cv-set-row active" href="https://gallery.keyforge.cards/card/troll-brobnar?p=1" rel="noopener" target="_blank"><span class="kf-cv-eye" role="img" aria-label="Shown printing"></span>`,
		`href="https://gallery.keyforge.cards/card/troll-brobnar?p=0"`,
		`<span class="kf-cv-set-name">Discovery #051</span>`,
		`<section class="kf-cv-related kf-cv-packet" data-mk-peek-group><h3 class="mk-card-sub">Menagerie packet: Clocks</h3><p class="kf-cv-packet-text">Clocks appear.</p><ul class="kf-cv-refs"><li><a class="kf-cv-related-card" data-mk-peek="https://gallery.keyforge.cards/peek/clock-logos" data-mk-peek-touch="none" href="https://gallery.keyforge.cards/card/clock-logos"`,
		`<h3 class="mk-card-sub">Evil twin</h3>`,
		`<a class="kf-cv-related-card" data-mk-peek="https://gallery.keyforge.cards/peek/troll-et" data-mk-peek-touch="none" href="https://gallery.keyforge.cards/card/troll-et" rel="noopener" target="_blank"><img src="https://img.example/et.webp" alt="" loading="lazy" width="60" height="84">`,
	} {
		if want = kfui.RewriteAssetURLs(want); !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}

	// The view has the shown printing only: one text and one artist.
	if n := strings.Count(html, `class="kf-cv-text"`); n != 1 {
		t.Errorf("%d texts, want 1", n)
	}

	// The packets come after the other related cards.
	if i, j := strings.Index(
		html,
		"Evil twin",
	), strings.Index(
		html,
		"Menagerie packet",
	); i < 0 ||
		j < i {
		t.Errorf("the packet is at %d, before the related cards at %d", j, i)
	}

	for _, notWant := range []string{"data-print", "hidden>", "<button", "<dt>Menagerie"} {
		if strings.Contains(html, notWant) {
			t.Errorf("has %s in\n%s", notWant, html)
		}
	}
}

func TestViewWithSiteHooks(t *testing.T) {
	t.Parallel()

	button := func(v cardview.Value, label templ.Component) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, `<button data-term="`+v.Term+`">`); err != nil {
				return err
			}

			if err := label.Render(ctx, w); err != nil {
				return err
			}

			_, err := io.WriteString(w, "</button>")

			return err
		})
	}
	o := cardview.Options{
		H1:        true,
		Close:     true,
		ImageID:   "zoom-img",
		AllPrints: true,
		Value:     button,
		CardLink: func(id string) templ.Attributes {
			return templ.Attributes{"href": "/?card=" + id, "data-card": id}
		},
		SetEnd:     func(p cardview.Print) templ.Component { return templ.Raw("<i>" + p.Set.Term + "</i>") },
		SetsBefore: templ.Raw("<ul>decks</ul>"),
		SetsEnd:    templ.Raw("<li>all</li>"),
		SetsAfter:  templ.Raw("<section>grid</section>"),
	}

	html := render(t, peek.Card(troll().View(o)))

	for _, want := range []string{
		`<h1 class="mk-card-title">Troll</h1>`,
		`id="zoom-img"`,
		`class="mk-card-close"`,
		`<button data-term="house:brobnar"><img class="kf-cv-icon"`,
		`<dt class="kf-cv-artist" data-print="0" hidden>Artist</dt>`,
		`<dt class="kf-cv-artist" data-print="1">Artist</dt>`,
		`<div class="kf-cv-text" data-print="0" hidden>`,
		`<div class="kf-cv-text" data-print="1">`,
		`<a class="kf-cv-mention" data-card="ogre-brobnar" href="/?card=ogre-brobnar">Ogre</a>`,
		`<ul>decks</ul><h2 class="mk-card-sub">Sets</h2>`,
		`<button type="button" aria-current="true" aria-pressed="true" class="kf-cv-print kf-cv-set-row active" data-img="https://img.example/discovery.webp" data-print="1" title="Discovery #051">`,
		`<i>set:discovery</i></li><li>all</li></ul><section>grid</section>`,
		`<a class="kf-cv-related-card" data-card="troll-et" href="/?card=troll-et">`,
	} {
		if want = kfui.RewriteAssetURLs(want); !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}
}

func TestTemplate(t *testing.T) {
	t.Parallel()

	html := render(t, troll().Template("card-0", cardview.Options{}))
	if !strings.HasPrefix(html, `<template id="card-0"><div class="mk-card">`) {
		t.Errorf("Template = %s", html)
	}
}

func TestSetRowsGroupTheHousesOfOneSet(t *testing.T) {
	t.Parallel()

	p := func(i int, set, full string) cardview.Print {
		return cardview.Print{Index: i, Full: full, Set: cardview.Value{Value: set}}
	}
	rows := cardview.SetRows([]cardview.Print{
		p(0, "mm", "Mass Mutation 001"), p(1, "mm", "Mass Mutation 001"),
		p(2, "men", "Menagerie 001"), p(3, "momu", "More Mutation 001"),
	}, 1)

	if len(rows) != 3 || len(rows[0].Variants) != 2 || len(rows[1].Variants) != 0 {
		t.Fatalf("rows = %+v", rows)
	}

	if !rows[0].Active || rows[0].Main.Index != 1 || rows[2].Active {
		t.Errorf("the shown printing 1 is not the main of the first row: %+v", rows[0])
	}
}

func TestEmptyCard(t *testing.T) {
	t.Parallel()

	html := render(t, peek.Card(cardview.Card{Title: "X"}.View(cardview.Options{})))
	for _, notWant := range []string{"<dt>", "kf-cv-text", "kf-cv-sets", "kf-cv-related"} {
		if strings.Contains(html, notWant) {
			t.Errorf("an empty card has %s:\n%s", notWant, html)
		}
	}
}

func TestCopyAndImage(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Image = "https://img.example/local.webp"
	c.Copy = []cardview.Value{{Value: "Maverick"}}

	html := render(t, peek.Card(c.View(cardview.Options{})))
	for _, want := range []string{
		`<img src="https://img.example/local.webp"`,
		`<dt>This copy</dt><dd class="kf-cv-values"><span class="kf-cv-list"><span class="kf-cv-item"><span class="kf-cv-value"> Maverick</span></span></span></dd>`,
	} {
		if want = kfui.RewriteAssetURLs(want); !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}
}

// TestHideSets checks that a view with HideSets has no set list and no
// house buttons, but keeps the text of the shown printing.
func TestHideSets(t *testing.T) {
	t.Parallel()

	html := render(t, peek.Card(troll().View(cardview.Options{HideSets: true})))

	for _, notWant := range []string{"kf-cv-sets", "kf-cv-print", ">Sets<"} {
		if strings.Contains(html, notWant) {
			t.Errorf("has %s in\n%s", notWant, html)
		}
	}

	if !strings.Contains(html, `<div class="kf-cv-text">`) {
		t.Errorf("no card text in\n%s", html)
	}
}

// TestDecklistIcon checks that the deck list icon takes its attributes.
func TestDecklistIcon(t *testing.T) {
	t.Parallel()

	var b strings.Builder
	if err := cardview.DecklistIcon(templ.Attributes{"class": "decklist-icon"}).
		Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	if s := b.String(); !strings.Contains(s, `class="decklist-icon"`) ||
		!strings.Contains(s, `viewBox="0 0 40 40"`) {
		t.Errorf("DecklistIcon = %s", s)
	}
}

// TestAfter checks that Print.After is a second text box under the card
// text, with its bold run.
func TestAfter(t *testing.T) {
	t.Parallel()

	c := troll()
	for i := range c.Prints {
		c.Prints[i].After = [][]cardview.TextPart{
			{{Text: "Skip:", Bold: true}, {Text: " Gain 1 Æmber."}},
		}
	}

	html := render(t, peek.Card(c.View(cardview.Options{HideSets: true})))

	text := strings.Index(html, `<div class="kf-cv-text">`)
	after := strings.Index(html, `<div class="kf-cv-text kf-cv-text-after">`)

	if text < 0 || after < text {
		t.Fatalf("no second text box after the card text in\n%s", html)
	}

	if !strings.Contains(html[after:], "<strong>Skip:</strong> Gain 1 Æmber.") {
		t.Errorf("no bold Skip: in\n%s", html[after:])
	}
}

// TestEnhanceValues checks that the Enhance row shows one icon for each
// enhancement, with the count and the name as the label, in the card text
// order and the houses last.
func TestEnhanceValues(t *testing.T) {
	name := func(k string) string {
		return map[string]string{"capture": "Capture", "draw": "Draw", "aember": "Æmber", "dis": "Dis"}[k]
	}
	vs := cardview.EnhanceValues(
		map[string]int{"draw": 1, "dis": 1, "capture": 2, "aember": 1},
		name,
	)

	var got []string
	for _, v := range vs {
		got = append(got, v.Value)
	}

	if strings.Join(got, ", ") != "1 Æmber, 2 Capture, 1 Draw, 1 Dis" ||
		vs[1].Term != "enhance:capture=2" {
		t.Errorf("EnhanceValues = %v", got)
	}

	html := render(t, cardview.Label(vs[1]))
	if strings.Count(html, kfui.Icon("bonus/capture.svg")) != 2 ||
		!strings.Contains(html, `role="img" aria-label="2 Capture" title="2 Capture"`) ||
		strings.Contains(html, "Capture</") {
		t.Errorf("Label = %s", html)
	}
}

func TestRulings(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Rulings = []cardview.Ruling{
		{
			Kind:     "faq",
			Question: "Does Troll heal?",
			Answer:   "Yes.",
			Date:     "2019-01-19",
			Source:   "Rulebook",
		},
		{
			Kind: "commentary", Answer: "Troll heals after it fights.",
			Sources: []cardview.Link{
				{Title: "Upgrades"}, {Title: "Issue #34", URL: "https://x.example/34"},
			},
		},
		{
			Kind:   "commentary",
			Answer: "Troll and Ogre both heal.",
			Mentions: []cardview.Mention{
				{ID: "troll-brobnar", Title: "Troll"},
				{ID: "ogre-brobnar", Title: "Ogre"},
			},
		},
	}

	html := render(t, peek.Card(c.View(cardview.Options{})))

	for _, want := range []string{
		"Rulings", ">FAQ<", "<strong>Q:</strong> Does Troll heal?",
		">Commentary<", "<p>Troll heals after it fights.</p>",
		`<div class="mk-card-below"><details class="kf-cv-related kf-cv-rulings mk-fold"><summary>`,
		`<span class="kf-cv-ruling-count">3</span>`,
		`<p>Troll and <a class="kf-cv-mention" ` + `data-mk-peek="https://gallery.keyforge.cards/peek/ogre-brobnar"`,
	} {
		if want = kfui.RewriteAssetURLs(want); !strings.Contains(html, want) {
			t.Errorf("the view has no %q", want)
		}
	}

	// HTML shows a run of spaces as one space.
	flat := strings.Join(strings.Fields(html), " ")
	for _, want := range []string{
		"2019-01-19 · Rulebook",
		`Upgrades · <a href="https://x.example/34" rel="noopener" target="_blank">Issue #34</a>`,
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("the view has no %q", want)
		}
	}

	if html := render(
		t,
		peek.Card(troll().View(cardview.Options{})),
	); strings.Contains(
		html,
		"kf-cv-rulings",
	) {
		t.Error("a card without rulings has the rulings section")
	}
}

// TestRulingCodexLink checks that the type line of a ruling has the Codex
// link on its right with the anchor of the card.
func TestRulingCodexLink(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Rulings = []cardview.Ruling{
		{
			Kind:     "faq",
			Question: "Q?",
			Answer:   "A.",
		},
		{Kind: "commentary", Answer: "Also a link."},
	}

	html := render(t, peek.Card(c.View(cardview.Options{})))
	flat := strings.Join(strings.Fields(html), " ")

	want := `<div class="kf-cv-ruling-head"><span class="kf-cv-ruling-kind">FAQ</span> ` +
		`<a class="mk-icon-btn mk-small kf-cv-ruling-codex" ` +
		`href="https://codex.keyforge.cards/#troll" rel="noopener" ` +
		`title="Open in the Codex" aria-label="Open in the Codex"><svg`
	if !strings.Contains(flat, want) {
		t.Errorf("the view has no %q", want)
	}

	if n := strings.Count(html, "kf-cv-ruling-codex"); n != 2 {
		t.Errorf("the view has %d Codex links, want 2", n)
	}
}

// TestSetRowEndsAtTheNumber checks that a set row of one printing shows no
// house icon after the number, also for a printing in another house.
func TestSetRowEndsAtTheNumber(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Prints[0].HouseIcon = cardview.HouseIcon("none", "No house")

	html := render(t, peek.Card(c.View(cardview.Options{})))
	if strings.Contains(html, "house/other.svg") {
		t.Errorf("house icon in the set row:\n%s", html)
	}
}

func TestPrintRarity(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Rarities = append(c.Rarities, cardview.Value{Value: "Anomaly"})
	c.Prints[0].Rarity = cardview.Value{Value: "Anomaly", Term: "rarity:anomaly"}
	c.Prints[1].Rarity = cardview.Value{Value: "Common", Term: "rarity:common"}

	shown := render(t, peek.Card(c.View(cardview.Options{})))
	if strings.Contains(shown, "Anomaly") || !strings.Contains(shown, "<dt>Rarity</dt>") {
		t.Errorf("the shown printing must have only its own rarity:\n%s", shown)
	}

	all := render(t, peek.Card(c.View(cardview.Options{AllPrints: true})))
	if !strings.Contains(all, `<dt data-print="0" hidden>Rarity</dt>`) ||
		!strings.Contains(
			all,
			`<dt data-print="1">Rarity</dt>`,
		) || strings.Contains(all, "Rarities") {
		t.Errorf("each printing must have its rarity:\n%s", all)
	}
}

func TestViewShowsTheArchitect(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Prints[1].Architect = cardview.Value{Value: "dmikalova", Term: "is:architect"}

	html := render(t, peek.Card(c.View(cardview.Options{})))

	want := `<dt class="kf-cv-architect">Architect</dt>`
	if !strings.Contains(html, want) || !strings.Contains(html, "dmikalova") {
		t.Errorf("the view has no architect row %q:\n%s", want, html)
	}

	if strings.Count(html, "kf-cv-architect") != 2 {
		t.Errorf("want one architect row, of the shown printing only:\n%s", html)
	}
}

func TestViewShowsTheCounters(t *testing.T) {
	t.Parallel()

	c := troll()
	c.Counters = []cardview.Value{{Value: "Doom", Term: "counter:doom"}}

	html := render(t, peek.Card(c.View(cardview.Options{})))

	if !strings.Contains(html, "<dt>Counter</dt>") || !strings.Contains(html, "Doom") {
		t.Errorf("the view has no counter row:\n%s", html)
	}

	c.Counters = append(c.Counters, cardview.Value{Value: "Time", Term: "counter:time"})

	html = render(t, peek.Card(c.View(cardview.Options{})))
	if !strings.Contains(html, "<dt>Counters</dt>") {
		t.Errorf("two counters must have the label Counters:\n%s", html)
	}
}

// TestCodexURL checks the anchor of a card in the Codex.
func TestCodexURL(t *testing.T) {
	t.Parallel()

	c := cardview.Card{
		Title: "Center of the Battleline", CodexTitle: "Center of the Battleline",
		Rulings: []cardview.Ruling{{Kind: "commentary"}, {Kind: "faq"}},
	}

	for kind, want := range map[string]string{
		"faq":        "https://codex.keyforge.cards/#center-of-the-battleline",
		"commentary": "https://codex.keyforge.cards/#center-of-the-battleline-2",
	} {
		if got := c.CodexURL(kind); got != want {
			t.Errorf("CodexURL(%q) = %q, want %q", kind, got, want)
		}
	}

	d := cardview.Card{
		Title:      "Bumpsy auf Deutsch",
		CodexTitle: "Ghosthawk's Call",
		Rulings:    []cardview.Ruling{{Kind: "ruling"}},
	}
	if got, want := d.CodexURL(
		"ruling",
	), "https://codex.keyforge.cards/#ghosthawks-call"; got != want {
		t.Errorf("English name: %q, want %q", got, want)
	}
}
