package searchdoc_test

import (
	"bytes"
	"context"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/dmikalova/keyforge-ui/searchdoc"
)

const introSample = `
title = "Search examples"

[[section]]
title = "Quick Examples"
intro = true
rows = "example"

[[example]]
examples = ["ooze"]
notes = "Name has ooze."

[[section]]
title = "Fields"
rows = "field"
sortable = true
columns = ["Query", "Meaning"]

[[field]]
name = "set"
examples = ["-set:aoa"]
notes = "Not in AoA."

[[section]]
title = "Sidebar"
rows = "sidebar"

[[sidebar]]
icon = "alpha"
notes = "A to Z."

[[sidebar]]
icon = "alhpa"
notes = "A typo."

[[section]]
title = "Keys"
rows = "key"

[[key]]
keys = ["Tab"]
notes = "Take the suggestion."
`

func page(t *testing.T) searchdoc.Page {
	t.Helper()

	return searchdoc.Page{
		Doc:       searchdoc.MustParse([]byte(introSample)),
		SearchURL: func(q string) string { return "/?q=" + url.QueryEscape(q) },
		Icons:     map[string]string{"alpha": "A to Z"},
		Keys:      templ.Raw(`<table class="keys"></table>`),
		Setting:   "decks.intro",
		Storage:   "kfdecks.intro",
	}
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()

	var b bytes.Buffer
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

func TestContent(t *testing.T) {
	t.Parallel()

	got := render(t, searchdoc.Content(page(t)))

	for _, want := range []string{
		`<h1 id="syntax-title">Search examples</h1>`,
		`data-intro-always="decks.intro"`,
		`data-intro-key="kfdecks.intro"`,
		`>Show on each visit</button>`,
		`href="/?q=ooze"`,
		`class="syntax-sort"`,
		`data-name="set:aoa"`,
		`data-mode="alpha" role="img" aria-label="A to Z"`,
		`<table class="keys"></table>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Content lacks %s", want)
		}
	}

	if strings.Contains(got, `id="intro-title"`) {
		t.Error("Content has the dialog's heading id")
	}
}

func TestIntroDialog(t *testing.T) {
	t.Parallel()

	got := render(t, searchdoc.IntroDialog(page(t)))

	for _, want := range []string{
		`<dialog id="intro"`,
		`<h2 id="intro-title">Quick Examples</h2>`,
		`data-intro-always="decks.intro"`,
		`href="/?q=ooze"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("IntroDialog lacks %s", want)
		}
	}

	if strings.Contains(got, "Not in AoA") {
		t.Error("IntroDialog shows a section other than the intro")
	}

	p := page(t)
	p.Doc.Sections = p.Doc.Sections[1:]

	if got := render(t, searchdoc.IntroDialog(p)); got != "" {
		t.Errorf("IntroDialog without an intro section = %q, want nothing", got)
	}
}

func TestUnknownIcons(t *testing.T) {
	t.Parallel()

	if got := page(t).UnknownIcons(); !slices.Equal(got, []string{"alhpa"}) {
		t.Errorf("UnknownIcons() = %q, want [alhpa]", got)
	}
}
