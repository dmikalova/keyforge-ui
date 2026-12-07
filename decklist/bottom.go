package decklist

import (
	"image"
	"strings"

	"golang.org/x/image/draw"
)

// The bottom of the image, under the rule: the token creature and the cards
// outside the houses on one or two lines, then the packets and "Enhanced".
// The constants place the most lines: 2 lines of cards and the packets.
// With fewer lines, the rule and the lines move down by bottomShift, so the
// last line is at the bottom and the accolade band above the rule is
// taller.
const (
	barRule  = 698.0
	barLeft  = 44.0
	barRight = 1156.0
	itemsMid = 730.0
	// itemLine is the space between the two lines of cards under the rule.
	itemLine = 34.0
	// barBase is the baseline of the packets under one line of cards. Under
	// two lines it is itemLine lower.
	barBase  = 790.0
	barSize  = 19.0
	itemSize = 20.0
	itemMin  = 13.0
	// itemOneMin is the smallest size of one line of cards. Cards that do
	// not fit at it take two lines.
	itemOneMin = 16.0
	itemGap    = 22.0
	itemGapMx  = 56.0
	// itemIconGap is the space after an icon and after the number.
	itemIconGap = 5.0
	barGap      = 24.0
	// capHalf is about half the cap height of the text under the rule.
	capHalf = 7.0
	// enhancedText is the mark of a deck with an enhanced card.
	enhancedText = "Enhanced"
)

// creatureType is the type icon of a token creature: a creature.
const creatureType = "type/creature.svg"

// item is one card under the rule. It shows like a row of a house: the icon
// in the place of the rarity, the number, the type icon and the name.
type item struct {
	c Card
	// kind is the icon in the place of the rarity: the token creature,
	// prophecy, archon power or tide icon.
	kind string
	// typ is the type icon, or "" for none.
	typ string
}

// items returns the cards under the rule: the token creature first, then
// the extras.
func (d Deck) items() []item {
	var out []item

	if d.Token != nil {
		out = append(out, item{c: *d.Token, kind: typePath(d.Token.Type), typ: creatureType})
	}

	for _, c := range d.Extras {
		out = append(out, item{c: c, kind: typePath(c.Type)})
	}

	return out
}

// barLines returns the lines under the rule: the lines of cards (0, 1 or
// 2), and whether the packets and "Enhanced" have a line.
func (p *painter) barLines() (cards int, bar bool) {
	if items := p.deck.items(); len(items) > 0 {
		cards = p.itemRows(items)
	}

	return cards, len(p.deck.Packets) > 0 || (p.deck.Enhanced() && !p.enhancedInline())
}

// bottomShift returns how far the rule and the lines under it move down,
// so that the last line is at the bottom: the space of the lines that the
// deck does not use.
func (p *painter) bottomShift() float64 {
	cards, bar := p.barLines()

	var last float64

	switch {
	case bar && cards > 0:
		last = barBase + float64(cards-1)*itemLine
	case bar:
		last = itemsMid + capHalf
	case cards > 0:
		last = itemsMid + float64(cards-1)*itemLine + capHalf
	default:
		last = itemsMid
	}

	return barBase + itemLine - last
}

// enhancedWidth returns the width in pixels of "Enhanced" and the space
// before it.
func (p *painter) enhancedWidth() int {
	return measure(p.fonts.face(p.fonts.bold, barSize*p.k), enhancedText) + p.s(barGap)
}

// enhancedInline reports whether "Enhanced" goes at the right end of the
// last line of cards: the deck has no packets, and the last line fits
// next to it at itemOneMin.
func (p *painter) enhancedInline() bool {
	items := p.deck.items()
	if !p.deck.Enhanced() || len(p.deck.Packets) > 0 || len(items) == 0 {
		return false
	}

	last := items
	if p.itemRows(items) > 1 {
		last = items[(len(items)+1)/2:]
	}

	w := sum(p.itemWidths(last, itemOneMin)) + p.s(itemGap)*(len(last)-1)

	return w <= p.s(barRight-barLeft)-p.enhancedWidth()
}

// bar draws the rule, the cards under it, and the line of the packets and
// "Enhanced". Without a card under the rule, the packets and "Enhanced" take
// the first line. All of it moves down by p.shift.
func (p *painter) bar() {
	ruleY := barRule + p.shift
	draw.Draw(p.dst, image.Rect(p.s(barLeft), p.s(ruleY), p.s(barRight), p.s(ruleY+1.5)),
		image.NewUniform(rule), image.Point{}, draw.Src)

	face := p.fonts.face(p.fonts.text, barSize*p.k)
	base := p.s(barBase + p.shift)

	if items := p.deck.items(); len(items) > 0 {
		if p.items(items) > 1 {
			base += p.s(itemLine)
		}
	} else {
		base = p.s(itemsMid+p.shift) + capHeight(face)/2
	}

	left, right := p.s(barLeft), p.s(barRight)

	if p.deck.Enhanced() && !p.enhancedInline() {
		bold := p.fonts.face(p.fonts.bold, barSize*p.k)
		w := measure(bold, enhancedText)
		drawText(p.dst, bold, enhancedText, right-w, base, blue)
		right -= w + p.s(barGap)
	}

	p.packets(base, left, right)
}

// packets draws the Menagerie packets of the deck in the middle of the
// line, left of "Enhanced" (right).
func (p *painter) packets(base, left, right int) {
	if len(p.deck.Packets) == 0 {
		return
	}

	names := make([]string, len(p.deck.Packets))
	for i, pk := range p.deck.Packets {
		names[i] = pk.Name
	}

	text := "Packets: " + strings.Join(names, " · ")
	ft := p.fonts.fitText(text, barSize*p.k, barSize*0.7*p.k, right-left)
	w := measure(ft.face, ft.text)
	// Center the text on the image, but keep it between left and right.
	x := min(max(p.dst.Bounds().Dx()/2-w/2, left), right-w)
	drawText(p.dst, ft.face, ft.text, x, base, muted)
}

// itemRows returns the lines of the cards under the rule: 1, or 2 if one
// line does not fit them at itemOneMin.
func (p *painter) itemRows(items []item) int {
	gap := p.s(itemGap)
	if len(items) == 1 ||
		sum(p.itemWidths(items, itemOneMin))+gap*(len(items)-1) <= p.s(barRight-barLeft) {
		return 1
	}

	return 2
}

// items draws the cards under the rule on the lines of itemRows. It
// returns the number of lines.
func (p *painter) items(items []item) int {
	mid := itemsMid + p.shift
	avail := p.s(barRight - barLeft)

	// last is the room of the last line: less the room of "Enhanced" if it
	// goes there.
	last := avail
	if p.enhancedInline() {
		last -= p.enhancedWidth()
	}

	lines := p.itemRows(items)
	if lines == 1 {
		p.itemLine(items, mid, last)
	} else {
		h := (len(items) + 1) / 2
		p.itemLine(items[:h], mid, avail)
		p.itemLine(items[h:], mid+itemLine, last)
	}

	if last < avail {
		p.enhancedAt(mid + float64(lines-1)*itemLine)
	}

	return lines
}

// enhancedAt draws "Enhanced" at the right end of the line at mid.
func (p *painter) enhancedAt(mid float64) {
	bold := p.fonts.face(p.fonts.bold, barSize*p.k)
	w := measure(bold, enhancedText)
	drawText(p.dst, bold, enhancedText, p.s(barRight)-w, p.s(mid)+capHeight(bold)/2, blue)
}

// itemLine draws cards on one line at mid, in avail pixels from the left.
// The text shrinks until every name fits, and the cards spread over the
// width with at most itemGapMx between them.
func (p *painter) itemLine(items []item, mid float64, avail int) {
	n := len(items)
	gap := p.s(itemGap)
	size := itemSize

	var widths []int

	for {
		widths = p.itemWidths(items, size)
		if sum(widths)+gap*(n-1) <= avail || size <= itemMin {
			break
		}

		size = max(size*0.95, itemMin)
	}

	total := sum(widths)
	if n > 1 {
		gap = min(max((avail-total)/(n-1), gap), p.s(itemGapMx))
	}

	// At the smallest size each card gets its share of the width, and a
	// name that is still too long is cut.
	if total+gap*(n-1) > avail {
		room := avail - gap*(n-1)
		for i, w := range widths {
			widths[i] = w * room / total
		}
	}

	x := p.s(barLeft)

	for i, it := range items {
		p.item(it, x, x+widths[i], size, mid)
		x += widths[i] + gap
	}
}

// item draws one card under the rule from x to end at size, on the line at
// mid.
func (p *painter) item(it item, x, end int, size, mid float64) {
	num := p.fonts.face(p.fonts.bold, size*p.k)
	base := p.s(mid) + capHeight(num)/2
	iy := p.s(mid - rowIcon/2)

	if icon := p.icon(it.kind, rowIcon); icon != nil {
		drawIcon(p.dst, icon, x, iy, muted)
		x += p.s(rowIcon + itemIconGap)
	}

	if it.c.Number != "" {
		drawText(p.dst, num, it.c.Number, x, base, ink)
		x += measure(num, it.c.Number) + p.s(itemIconGap)
	}

	if icon := p.icon(it.typ, rowIcon); icon != nil {
		drawIcon(p.dst, icon, x, iy, muted)
		x += p.s(rowIcon + itemIconGap)
	}

	ft := p.fonts.fitText(it.c.Title, size*p.k, size*p.k, end-x)
	drawText(p.dst, ft.face, ft.text, x, base, ink)
}

// itemWidths returns the width in pixels of each card under the rule at
// size. It counts the space of each icon path, so the line layout does not
// depend on the icons that loaded.
func (p *painter) itemWidths(items []item, size float64) []int {
	num := p.fonts.face(p.fonts.bold, size*p.k)
	widths := make([]int, len(items))

	for i, it := range items {
		w := measure(p.fonts.textFace(it.c.Title, size*p.k), it.c.Title)

		for _, path := range []string{it.kind, it.typ} {
			if path != "" {
				w += p.s(rowIcon + itemIconGap)
			}
		}

		if it.c.Number != "" {
			w += measure(num, it.c.Number) + p.s(itemIconGap)
		}

		widths[i] = w
	}

	return widths
}

func sum(v []int) int {
	t := 0
	for _, x := range v {
		t += x
	}

	return t
}
