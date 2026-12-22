package cardview

import (
	"regexp"
	"slices"
	"strings"

	kfui "github.com/dmikalova/keyforge-ui"
)

// TextPart is a run of card text. Bold runs are the ability triggers.
type TextPart struct {
	Text string
	Bold bool
	// Link is the ID of the card that the text names, or empty.
	Link string
	// Icon is an icon in the text, for example the tide icon of {tide}.
	// The run then has no text.
	Icon Icon
	// Changed marks words that differ from the card text, in a side-by-side
	// view of the printings.
	Changed bool
}

// Mention is another card that a card text names: its gallery card ID and
// its title (card.Mention of keyforge-data).
type Mention struct {
	ID    string
	Title string
}

// TextLines returns a card text as lines of text parts: the triggers bold,
// the names of the mentioned cards as links, and the icon tokens as icons.
// self is the ID of the card: its own name is not a link.
func TextLines(text string, mentions []Mention, self string) [][]TextPart {
	var out [][]TextPart

	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, IconParts(LinkParts(TextParts(line), mentions, self)))
		}
	}

	return out
}

// FlavorLines returns a flavor text as lines, with the names of the
// mentioned cards as links. An attribution ("—Name") is its own line.
func FlavorLines(flavor string, mentions []Mention, self string) [][]TextPart {
	var out [][]TextPart

	for line := range strings.SplitSeq(flavor, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, LinkParts([]TextPart{{Text: line}}, mentions, self))
		}
	}

	return out
}

// triggerRe finds a trigger list at the start of a line, a sentence, or a
// quote: "Play:", "Fight/Reap:", "Play/After Fight/After Reap:", "Before
// Fight:", "Reveal:". A trigger in quotes is bold too: the card prints it
// bold, and it is the trigger of the card that gains it. A trigger after an icon token
// ("{tide} Play:") is bold, with its colon.
var triggerRe = regexp.MustCompile(
	`(?:^|[.!”"’]\s+|[“"‘]|}\s*)((?:(?:After |Before )?(?:Play|Fight|Reap|Action|Omni|Destroyed|Leaves Play|Scrap|Fate|Reveal)/?)+:)`,
)

// TextParts splits a line of card text into runs, with the trigger lists
// bold.
func TextParts(line string) []TextPart {
	var out []TextPart

	last := 0

	for _, m := range triggerRe.FindAllStringSubmatchIndex(line, -1) {
		start, end := m[2], m[3]
		if start > last {
			out = append(out, TextPart{Text: line[last:start]})
		}

		out = append(out, TextPart{Text: line[start:end], Bold: true})
		last = end
	}

	if last < len(line) {
		out = append(out, TextPart{Text: line[last:]})
	}

	return out
}

// LinkParts splits the plain runs of parts at the names of the mentioned
// cards. Each name becomes a run with the card's ID as its link. A longer
// name wins over a shorter name that it contains. The card's own name is
// not a link.
func LinkParts(parts []TextPart, mentions []Mention, self string) []TextPart {
	ms := slices.Clone(mentions)
	ms = slices.DeleteFunc(ms, func(m Mention) bool { return m.ID == self || m.Title == "" })
	slices.SortFunc(ms, func(a, b Mention) int { return len(b.Title) - len(a.Title) })

	if len(ms) == 0 {
		return parts
	}

	var out []TextPart

	for _, p := range parts {
		if p.Bold || p.Link != "" {
			out = append(out, p)

			continue
		}

		out = append(out, splitMentions(p.Text, ms)...)
	}

	return out
}

// splitMentions splits text at the first, longest mention, then splits the
// rest the same way.
func splitMentions(text string, ms []Mention) []TextPart {
	if text == "" {
		return nil
	}

	best, at := -1, len(text)

	for i, m := range ms {
		if j := strings.Index(text, m.Title); j >= 0 && j < at {
			best, at = i, j
		}
	}

	if best < 0 {
		return []TextPart{{Text: text}}
	}

	m := ms[best]

	var out []TextPart
	if at > 0 {
		out = append(out, TextPart{Text: text[:at]})
	}

	out = append(out, TextPart{Text: m.Title, Link: m.ID})

	return append(out, splitMentions(text[at+len(m.Title):], ms)...)
}

// textIcons are the icon tokens in the card text of the dataset. The tide
// icon is in color, as in the card text of the printed cards.
var textIcons = map[string]Icon{
	"{tide}": {URL: kfui.Icon("stat/tide.svg"), Label: "Tide"},
}

// IconParts puts the icons of the printed card in the plain runs of parts:
// "{tide}" becomes the tide icon, an amount of Æmber or damage ("2 Æmber",
// "3 damage") becomes the number and the icon, and the Enhance list
// ("Enhance capture capture.", "Enhance Dis.") becomes the bonus and house
// icons.
func IconParts(parts []TextPart) []TextPart {
	var out []TextPart

	for _, p := range parts {
		if p.Bold || p.Link != "" {
			out = append(out, p)

			continue
		}

		for _, q := range splitIcons(p.Text) {
			if q.Icon.URL != "" {
				out = append(out, q)

				continue
			}

			out = append(out, printedIcons(q.Text)...)
		}
	}

	return out
}

// printedRe finds the words that the printed card shows as icons: an
// Enhance list, and an amount of Æmber or damage.
var printedRe = regexp.MustCompile(
	`\bEnhance ((?:(?:Æmber|capture|damage|draw|discard|power|Star Alliance|Ironyx Rebels|[A-Z][a-z]+) ?)+)\.` +
		`|(\+?\b(?:\d+|X)) (Æmber|damage)\b`,
)

// printedIcons splits text at the words that the printed card shows as
// icons.
func printedIcons(text string) []TextPart {
	var out []TextPart

	last := 0

	for _, m := range printedRe.FindAllStringSubmatchIndex(text, -1) {
		var icons []TextPart

		if m[2] >= 0 {
			list := enhanceList(text[m[2]:m[3]])
			if list == nil {
				continue
			}

			icons = append(append([]TextPart{{Text: "Enhance "}}, list...), TextPart{Text: "."})
		} else {
			word := text[m[6]:m[7]]
			kind := map[string]string{"Æmber": "aember", "damage": "damage"}[word]
			icons = []TextPart{{Text: text[m[4]:m[5]]}, {Icon: EnhanceIcon(kind, word)}}
		}

		if m[0] > last {
			out = append(out, TextPart{Text: text[last:m[0]]})
		}

		out = append(out, icons...)
		last = m[1]
	}

	if last < len(text) {
		out = append(out, TextPart{Text: text[last:]})
	}

	return out
}

// enhanceList returns the icons of an Enhance list such as "capture capture"
// or "Star Alliance", or nil if a word is not a bonus icon or a house.
func enhanceList(list string) []TextPart {
	var out []TextPart

	words := strings.Fields(list)
	for i := 0; i < len(words); i++ {
		key := strings.ToLower(words[i])
		if key == "æmber" {
			key = "aember"
		}

		if i+1 < len(words) && houseIcons[key+strings.ToLower(words[i+1])] {
			key += strings.ToLower(words[i+1])
			i++
		}

		if !enhanceIcons[key] && !houseIcons[key] {
			return nil
		}

		out = append(out, TextPart{Icon: EnhanceIcon(key, Capitalize(key))})
	}

	return out
}

func splitIcons(text string) []TextPart {
	best, at := "", len(text)

	for tok := range textIcons {
		if j := strings.Index(text, tok); j >= 0 && j < at {
			best, at = tok, j
		}
	}

	if best == "" {
		if text == "" {
			return nil
		}

		return []TextPart{{Text: text}}
	}

	var out []TextPart
	if at > 0 {
		out = append(out, TextPart{Text: text[:at]})
	}

	out = append(out, TextPart{Icon: textIcons[best]})

	return append(out, splitIcons(text[at+len(best):])...)
}

// Capitalize starts s with a capital letter: "anomaly" is "Anomaly".
func Capitalize(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}
