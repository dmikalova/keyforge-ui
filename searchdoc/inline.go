package searchdoc

import (
	"context"
	"html"
	"io"
	"strings"

	"github.com/a-h/templ"
)

// Inline renders a text of the doc: `x` as code, and [`q`] as a link to the
// search of q, at the URL that searchURL gives.
func Inline(text string, searchURL func(q string) string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		var b strings.Builder

		for _, sp := range spans(strings.Join(strings.Fields(text), " ")) {
			esc := html.EscapeString(sp.text)

			switch {
			case sp.link:
				b.WriteString(`<a rel="nofollow" href="` + html.EscapeString(searchURL(sp.text)) +
					`"><code>` + esc + `</code></a>`)
			case sp.code:
				b.WriteString("<code>" + esc + "</code>")
			default:
				b.WriteString(esc)
			}
		}

		_, err := io.WriteString(w, b.String())

		return err
	})
}
