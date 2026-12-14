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
//	title = "Sidebar"                    # optional: an h2 heading
//	text = """
//	Paragraphs, with a blank line between them.
//	"""
//	columns = ["Query", "Meaning"]       # optional: the table header
//	fields = true                        # optional: the field table goes here
//
//	[[section.row]]                      # a table row of the section
//	term = "a or b"
//	text = "One of the terms matches."
//
//	[[field]]                            # one row of the field table
//	name = "set"
//	alias = "s"
//	examples = ["s:aoa", 'set:"Worlds Collide"']
//	notes = "The set code, slug, or name."
//
// In a text, `x` is code, and [`q`] is the query q as a link to its search.
package searchdoc

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// Doc is the content of a search examples page.
type Doc struct {
	Title    string    `toml:"title"`
	Hints    []string  `toml:"hints"`
	Sections []Section `toml:"section"`
	Fields   []Field   `toml:"field"`
}

// Section is one part of the page: a heading, paragraphs and a table.
type Section struct {
	Title   string   `toml:"title"`
	Text    string   `toml:"text"`
	Columns []string `toml:"columns"`
	Rows    []Row    `toml:"row"`
	// Fields puts the field table of the site after the text.
	Fields bool `toml:"fields"`
}

// Row is one row of a table: a term in code and its text.
type Row struct {
	Term string `toml:"term"`
	Text string `toml:"text"`
}

// Field is one row of the field table.
type Field struct {
	Name     string   `toml:"name"`
	Alias    string   `toml:"alias"`
	Examples []string `toml:"examples"`
	Notes    string   `toml:"notes"`
}

// Parse reads a Doc. An unknown key, an empty section, a row without a
// term, and a field without a name are errors, so a typo does not hide
// text.
func Parse(b []byte) (Doc, error) {
	var d Doc

	md, err := toml.NewDecoder(bytes.NewReader(b)).Decode(&d)
	if err != nil {
		return Doc{}, fmt.Errorf("searchdoc: %w", err)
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

	for i, s := range d.Sections {
		if s.Title == "" && s.Text == "" && len(s.Rows) == 0 && !s.Fields {
			errs = append(errs, fmt.Errorf("searchdoc: section %d is empty", i+1))
		}

		for _, r := range s.Rows {
			if r.Term == "" {
				errs = append(
					errs,
					fmt.Errorf("searchdoc: section %q has a row without a term", s.Title),
				)
			}
		}
	}

	seen := map[string]bool{}

	for _, f := range d.Fields {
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

// Field returns the field with the name.
func (d Doc) Field(name string) (Field, bool) {
	for _, f := range d.Fields {
		if f.Name == name {
			return f, true
		}
	}

	return Field{}, false
}

// Queries returns every query of the doc that the page runs as a search:
// the hints, the field examples, and the links in the texts. A test of the
// site parses each one, so a typo fails the build.
func (d Doc) Queries() []string {
	out := append([]string(nil), d.Hints...)

	texts := make([]string, 0, len(d.Sections)+len(d.Fields))
	for _, s := range d.Sections {
		texts = append(texts, s.Text)
		for _, r := range s.Rows {
			texts = append(texts, r.Text)
		}
	}

	for _, f := range d.Fields {
		out = append(out, f.Examples...)
		texts = append(texts, f.Notes)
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
