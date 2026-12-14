package searchdoc_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-ui/searchdoc"
)

const sample = `
title = "Search examples"
hints = ["house:dis"]

[[section]]
text = """
Type terms in the query box.
Terms next to each other must all match.

A second paragraph with ` + "`code`" + ` and [` + "`sort:name`" + `].
"""
columns = ["Query", "Meaning"]

[[section.row]]
term = "a or b, -a"
text = "One of the terms matches: [` + "`h:dis or h:mars`" + `]."

[[section]]
title = "Sidebar"

[[section.row]]
icon = "sort-az"
text = "A to Z."

[[section]]
title = "Fields"
fields = true

[[field]]
name = "set"
alias = "s"
examples = ["s:aoa", 'set:"Worlds Collide"']
notes = "See [` + "`first:wc`" + `]."
`

func TestParse(t *testing.T) {
	t.Parallel()

	d, err := searchdoc.Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}

	if d.Title != "Search examples" || len(d.Sections) != 3 || len(d.Fields) != 1 {
		t.Fatalf("doc = %+v", d)
	}

	if got := d.Sections[0].Paragraphs(); len(got) != 2 ||
		got[0] != "Type terms in the query box. Terms next to each other must all match." {
		t.Errorf("paragraphs = %q", got)
	}

	if got := d.Sections[0].Rows; len(got) != 1 || got[0].Term != "a or b, -a" {
		t.Errorf("rows = %+v", got)
	}

	if r := d.Sections[1].Rows[0]; r.Query() || r.Icon != "sort-az" {
		t.Errorf("icon row = %+v", r)
	}

	if !d.Sections[2].Fields {
		t.Error("the Fields section has no field table")
	}

	if f, ok := d.Field("set"); !ok || f.Alias != "s" || len(f.Examples) != 2 {
		t.Errorf("Field(set) = %+v, %v", f, ok)
	}

	want := []string{
		"house:dis",
		"a or b",
		"-a",
		"s:aoa",
		`set:"Worlds Collide"`,
		"sort:name",
		"h:dis or h:mars",
		"first:wc",
	}
	if got := d.Queries(); !slices.Equal(got, want) {
		t.Errorf("Queries() = %q, want %q", got, want)
	}
}

func TestHintPool(t *testing.T) {
	t.Parallel()

	d := searchdoc.MustParse([]byte(sample + `
[[field]]
name = "house"
examples = ["house:dis", "h:mars"]

[[section]]
nohints = true

[[section.row]]
term = "sort:name"
`))

	want := []string{"house:dis", "s:aoa", "h:mars", "a or b", "-a"}
	if got := d.HintPool(9); !slices.Equal(got, want) {
		t.Errorf("HintPool(9) = %q, want %q", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	for name, src := range map[string]string{
		"unknown key":      "titel = \"x\"",
		"empty section":    "[[section]]",
		"row without term": "[[section]]\ntext = \"x\"\n[[section.row]]\ntext = \"y\"",
		"field twice":      "[[field]]\nname = \"set\"\n[[field]]\nname = \"set\"",
		"field no name":    "[[field]]\nalias = \"s\"",
		"bad toml":         "title = ",
	} {
		if _, err := searchdoc.Parse([]byte(src)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestInline(t *testing.T) {
	t.Parallel()

	var b bytes.Buffer

	url := func(q string) string { return "/?q=" + strings.ReplaceAll(q, " ", "+") }
	if err := searchdoc.Inline("Use `<x>` or\n  [`h:dis or h:mars`] & more.", url).
		Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	want := `Use <code>&lt;x&gt;</code> or <a rel="nofollow" href="/?q=h:dis+or+h:mars">` +
		`<code>h:dis or h:mars</code></a> &amp; more.`
	if b.String() != want {
		t.Errorf("Inline =\n%s\nwant\n%s", b.String(), want)
	}
}
