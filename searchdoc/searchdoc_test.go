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
rows = "operator"

[[operator]]
examples = ["a or b", "-a"]
notes = "One of the terms matches: [` + "`h:dis or h:mars`" + `]."

[[section]]
title = "Sidebar"
rows = "sidebar"

[[sidebar]]
icon = "sort-az"
notes = "A to Z."

[[section]]
title = "Fields"
rows = "field"
sortable = true

[[field]]
name = "set"
alias = "s"
examples = ["s:aoa", 'set:"Worlds Collide"']
notes = "See [` + "`first:wc`" + `]."

[[section]]
title = "Keys"
rows = "key"

[[key]]
keys = ["+", "-"]
notes = "Zoom."
`

func TestParse(t *testing.T) {
	t.Parallel()

	d, err := searchdoc.Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}

	if d.Title != "Search examples" || len(d.Sections) != 4 || len(d.Fields()) != 1 {
		t.Fatalf("doc = %+v", d)
	}

	if got := d.Sections[0].Paragraphs(); len(got) != 2 ||
		got[0] != "Type terms in the query box. Terms next to each other must all match." {
		t.Errorf("paragraphs = %q", got)
	}

	if got := d.Rows(
		"operator",
	); len(got) != 1 ||
		!slices.Equal(got[0].Examples, []string{"a or b", "-a"}) {
		t.Errorf("rows = %+v", got)
	}

	if r := d.Rows("sidebar")[0]; r.Query() || r.Icon != "sort-az" {
		t.Errorf("icon row = %+v", r)
	}

	if s := d.Sections[2]; s.Table != searchdoc.FieldTable || !s.Sortable {
		t.Errorf("field section = %+v", s)
	}

	if f, ok := d.Field("set"); !ok || f.Alias != "s" || len(f.Examples) != 2 {
		t.Errorf("Field(set) = %+v, %v", f, ok)
	}

	if k := d.Rows(
		"key",
	); len(k) != 1 || !slices.Equal(k[0].Keys, []string{"+", "-"}) ||
		k[0].Query() {
		t.Errorf("keys = %+v", k)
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
[[section]]
nohints = true
rows = "directive"

[[directive]]
examples = ["sort:name"]
`))

	want := []string{"house:dis", "a or b", "-a", "s:aoa"}
	if got := d.HintPool(9); !slices.Equal(got, want) {
		t.Errorf("HintPool(9) = %q, want %q", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	for name, src := range map[string]string{
		"unknown key":      "titel = \"x\"",
		"empty section":    "[[section]]",
		"row without term": "[[section]]\nrows = \"flag\"\n[[flag]]\nnotes = \"y\"",
		"old row key":      "[[section]]\nrows = \"flag\"\n[[flag]]\nterm = \"is:x\"",
		"table not shown":  "[[section]]\ntitle = \"x\"\n[[flag]]\nexamples = [\"is:x\"]",
		"table missing":    "[[section]]\nrows = \"flag\"",
		"table twice":      "[[section]]\nrows = \"flag\"\n[[section]]\nrows = \"flag\"\n[[flag]]\nexamples = [\"a\"]",
		"field twice":      "[[section]]\nrows = \"field\"\n[[field]]\nname = \"set\"\nexamples = [\"s:a\"]\n[[field]]\nname = \"set\"\nexamples = [\"s:a\"]",
		"field no name":    "[[section]]\nrows = \"field\"\n[[field]]\nalias = \"s\"\nexamples = [\"s:a\"]",
		"bad toml":         "title = ",
		"intro twice":      "[[section]]\nintro = true\nrows = \"a\"\n[[a]]\nexamples = [\"x\"]\n[[section]]\nintro = true\nrows = \"b\"\n[[b]]\nexamples = [\"y\"]",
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
