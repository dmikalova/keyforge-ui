package searchdoc

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Page is what a site gives to show a Doc: Content for the search examples
// page and the Help dialog, and IntroDialog for the first visit. The site
// loads the style sheet and the script (kfui.SearchDocCSS and
// kfui.SearchDocJS).
type Page struct {
	Doc Doc
	// SearchURL returns the URL of the search of a query.
	SearchURL func(q string) string
	// Icons are the screen reader labels of the icons that an icon row can
	// name: the order icons of the sidebar (mklv-ui facets).
	Icons map[string]string
	// Keys is the table of the keys of the site (mklv-ui layout.KeysTable),
	// for the section of the key table.
	Keys templ.Component
	// Setting is the account setting of the first-visit choice, such as
	// gallery.intro, and Storage its localStorage key.
	Setting, Storage string
}

// UnknownIcons returns the icon names of the rows that Icons has no label
// for, so a test can fail on a typo.
func (p Page) UnknownIcons() []string {
	var out []string

	for _, s := range p.Doc.Sections {
		for _, r := range p.Doc.Rows(s.Table) {
			if _, ok := p.Icons[r.Icon]; r.Icon != "" && !ok {
				out = append(out, r.Icon)
			}
		}
	}

	return out
}

// sortName is the sort key of a row: its first query without a leading
// minus sign, or its icon.
func sortName(r Row) string {
	if len(r.Examples) > 0 {
		return strings.ToLower(strings.TrimPrefix(r.Examples[0], "-"))
	}

	return r.Icon
}

// rowAttrs are the attributes of a table row: its place in the file and
// its sort key, for the sort button (searchdoc.js).
func rowAttrs(i int, r Row) templ.Attributes {
	return templ.Attributes{"data-o": strconv.Itoa(i), "data-name": sortName(r)}
}

// introScript closes the intro dialog right before it, which is open in the
// HTML, before the first paint: for a reader whose storage key (the
// data-intro-key of its button) holds "seen", and for a URL with a dialog
// parameter. ui.js then opens the dialog of the URL, also the intro. The
// text is the same for each page, so a site with a strict policy can add
// one hash.
const introScript = `(() => {
  const d = document.currentScript.previousElementSibling;
  const key = d.querySelector("[data-intro-key]")?.dataset.introKey;
  let v = null;
  try { v = key && localStorage.getItem(key); } catch {}
  if (v === "seen" || new URLSearchParams(location.search).has("dialog")) d.close();
})();`

// introAttrs are the attributes of the "Show on each visit" button.
func (p Page) introAttrs() templ.Attributes {
	return templ.Attributes{
		"data-intro-always": p.Setting,
		"data-intro-key":    p.Storage,
	}
}
