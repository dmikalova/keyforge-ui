// Package searchdoc reads the search examples page of a site from a TOML
// file, so the text is easy to read and edit. The site renders the page
// with its own templates: Doc is the content, and Inline renders one text.
//
// The file has these keys:
//
//	title = "Search examples"
//	hints = ["house:dis", "power>=5"]   # the hints of the empty search bar
//
//	[[section]]                          # one part of the page, in order
//	title = "Flags"                      # optional: an h2 heading
//	text = """
//	Paragraphs, with a blank line between them.
//	"""
//	columns = ["Example", "Notes"]       # optional: the table header
//	rows = "flag"                        # optional: the table of the section
//	sortable = true                      # optional: the reader can sort it
//	nohints = true                       # optional: the rows are no hints
//	intro = true                         # optional: the first-visit dialog
//
//	[[flag]]                             # a row of the table named "flag"
//	examples = ["is:anomaly", "-is:anomaly"]
//	notes = "A card with an anomaly printing."
//
//	[[field]]                            # a field row also has a name
//	name = "set"
//	alias = "s"
//	examples = ["s:aoa", 'set:"Worlds Collide"']
//	notes = "The set code, slug, or name."
//
//	[[sidebar]]                          # a row with an icon of the site
//	icon = "alpha"
//	notes = "The values sort A to Z."
//
//	[[key]]                              # a row of the keys of the site
//	keys = ["+", "-"]
//	notes = "Make the cards larger or smaller."
//
// Each table is a top-level array, so a row header names its table. Each
// table belongs to one section, and the sections show them in file order.
// In a text, `x` is code, and [`q`] is the query q as a link to its search.
package searchdoc

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

// Doc is the content of a search examples page.
type Doc struct {
	Title    string
	Hints    []string
	Sections []Section
	tables   map[string][]Row
}

// Section is one part of the page: a heading, paragraphs and a table.
type Section struct {
	Title   string   `toml:"title"`
	Text    string   `toml:"text"`
	Columns []string `toml:"columns"`
	// Table names the top-level array of the rows of the section.
	Table string `toml:"rows"`
	// Sortable lets the reader sort the rows A to Z.
	Sortable bool `toml:"sortable"`
	// NoHints keeps the rows out of HintPool, for rows such as directives
	// that select no cards.
	NoHints bool `toml:"nohints"`
	// Intro marks the section that the first visit shows in a dialog
	// (IntroDialog), with the "Show on each visit" button.
	Intro bool `toml:"intro"`
}

// Row is one row of a table. Examples are queries, and the site shows each
// as a link to its search. An icon row shows the icon of that name, and a
// key row shows its keys. A field row names its field.
type Row struct {
	Name     string   `toml:"name"`
	Alias    string   `toml:"alias"`
	Icon     string   `toml:"icon"`
	Keys     []string `toml:"keys"`
	Examples []string `toml:"examples"`
	Notes    string   `toml:"notes"`
}

// Query reports if the row shows queries.
func (r Row) Query() bool { return len(r.Examples) > 0 }

// FieldTable is the name of the table of the fields.
const FieldTable = "field"

// Parse reads a Doc. An unknown key, an empty section, a table that no
// section shows, a row without content, and a field without a name are
// errors, so a typo does not hide text.
func Parse(b []byte) (Doc, error) {
	var raw map[string]toml.Primitive

	md, err := toml.NewDecoder(bytes.NewReader(b)).Decode(&raw)
	if err != nil {
		return Doc{}, fmt.Errorf("searchdoc: %w", err)
	}

	d := Doc{tables: map[string][]Row{}}

	var errs []error

	decode := func(key string, v any) {
		if p, ok := raw[key]; ok {
			if err := md.PrimitiveDecode(p, v); err != nil {
				errs = append(errs, fmt.Errorf("searchdoc: %s: %w", key, err))
			}
		}
	}

	decode("title", &d.Title)
	decode("hints", &d.Hints)
	decode("section", &d.Sections)

	for _, s := range d.Sections {
		if s.Table == "" {
			continue
		}

		if _, ok := raw[s.Table]; !ok {
			errs = append(
				errs,
				fmt.Errorf(
					"searchdoc: section %q shows the table %q, which has no rows",
					s.Title,
					s.Table,
				),
			)

			continue
		}

		var rows []Row

		decode(s.Table, &rows)
		d.tables[s.Table] = rows
	}

	for key := range raw {
		if key != "title" && key != "hints" && key != "section" && d.tables[key] == nil {
			errs = append(errs, fmt.Errorf("searchdoc: unknown key or table %s", key))
		}
	}

	if len(errs) > 0 {
		return Doc{}, errors.Join(errs...)
	}

	if u := md.Undecoded(); len(u) > 0 {
		return Doc{}, fmt.Errorf("searchdoc: unknown key %s", u[0])
	}

	return d, d.check()
}

// MustParse is Parse for an embedded file: it panics on an error.
func MustParse(b []byte) Doc {
	d, err := Parse(b)
	if err != nil {
		panic(err)
	}

	return d
}

func (d Doc) check() error {
	var errs []error

	shown := map[string]bool{}

	for i, s := range d.Sections {
		if s.Title == "" && s.Text == "" && s.Table == "" {
			errs = append(errs, fmt.Errorf("searchdoc: section %d is empty", i+1))
		}

		if shown[s.Table] {
			errs = append(errs, fmt.Errorf("searchdoc: the table %q is in two sections", s.Table))
		}

		if s.Table != "" {
			shown[s.Table] = true
		}

		for _, r := range d.tables[s.Table] {
			if !r.Query() && r.Icon == "" && len(r.Keys) == 0 {
				errs = append(
					errs,
					fmt.Errorf(
						"searchdoc: the table %q has a row without examples, icon or keys",
						s.Table,
					),
				)
			}
		}
	}

	if n := len(
		slices.DeleteFunc(slices.Clone(d.Sections), func(s Section) bool { return !s.Intro }),
	); n > 1 {
		errs = append(errs, fmt.Errorf("searchdoc: %d sections have intro = true", n))
	}

	seen := map[string]bool{}

	for _, f := range d.tables[FieldTable] {
		switch {
		case f.Name == "":
			errs = append(errs, errors.New("searchdoc: a field has no name"))
		case seen[f.Name]:
			errs = append(errs, fmt.Errorf("searchdoc: field %q is in the file twice", f.Name))
		}

		seen[f.Name] = true
	}

	return errors.Join(errs...)
}

// IntroSection returns the section with intro = true.
func (d Doc) IntroSection() (Section, bool) {
	i := slices.IndexFunc(d.Sections, func(s Section) bool { return s.Intro })
	if i < 0 {
		return Section{}, false
	}

	return d.Sections[i], true
}

// KeyTable is the name of the table of the keys of a site. Page shows the
// keys table of the site (Page.Keys) in its section.
const KeyTable = "key"

// Rows returns the rows of the table with the name.
func (d Doc) Rows(table string) []Row { return d.tables[table] }

// Fields returns the rows of the field table.
func (d Doc) Fields() []Row { return d.tables[FieldTable] }

// Field returns the field row with the name.
func (d Doc) Field(name string) (Row, bool) {
	i := slices.IndexFunc(d.Fields(), func(r Row) bool { return r.Name == name })
	if i < 0 {
		return Row{}, false
	}

	return d.Fields()[i], true
}

// Queries returns every query of the doc that the page runs as a search:
// the hints, the row examples, and the links in the texts. A test of the
// site parses each one, so a typo fails the build.
func (d Doc) Queries() []string {
	out := append([]string(nil), d.Hints...)

	var texts []string

	for _, s := range d.Sections {
		texts = append(texts, s.Text)
		for _, r := range d.tables[s.Table] {
			out = append(out, r.Examples...)
			texts = append(texts, r.Notes)
		}
	}

	for _, t := range texts {
		for _, sp := range spans(t) {
			if sp.link {
				out = append(out, sp.text)
			}
		}
	}

	return out
}

// HintPool returns the hints of the empty search bar: the hints, then the
// row examples of the sections without NoHints, each once, that have at
// most maxLen characters. A site picks one at random, so a new field
// example or flag row is a hint without an edit of the hints.
func (d Doc) HintPool(maxLen int) []string {
	all := append([]string(nil), d.Hints...)

	for _, s := range d.Sections {
		if s.NoHints {
			continue
		}

		for _, r := range d.tables[s.Table] {
			all = append(all, r.Examples...)
		}
	}

	var out []string

	seen := map[string]bool{}

	for _, q := range all {
		if !seen[q] && utf8.RuneCountInString(q) <= maxLen {
			seen[q] = true
			out = append(out, q)
		}
	}

	return out
}

// Paragraphs returns the paragraphs of the text of the section: the parts
// between blank lines, each on one line.
func (s Section) Paragraphs() []string {
	var out []string

	for p := range strings.SplitSeq(strings.TrimSpace(s.Text), "\n\n") {
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			out = append(out, p)
		}
	}

	return out
}

// span is one part of a text: plain text, code, or a query link.
type span struct {
	text       string
	code, link bool
}

var markup = regexp.MustCompile("\\[`([^`]+)`\\]|`([^`]+)`")

func spans(t string) []span {
	var out []span

	last := 0
	for _, m := range markup.FindAllStringSubmatchIndex(t, -1) {
		if m[0] > last {
			out = append(out, span{text: t[last:m[0]]})
		}

		if m[2] >= 0 {
			out = append(out, span{text: t[m[2]:m[3]], code: true, link: true})
		} else {
			out = append(out, span{text: t[m[4]:m[5]], code: true})
		}

		last = m[1]
	}

	if last < len(t) {
		out = append(out, span{text: t[last:]})
	}

	return out
}
