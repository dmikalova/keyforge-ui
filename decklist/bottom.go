package decklist

import (
	"image"
	"strings"

	"golang.org/x/image/draw"
)

// The bottom of the image, under the rule: the token creature and the cards
// outside the houses on the first line, and the packets and "Enhanced" on
// the second line.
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

// bar draws the rule, the cards under it, and the line of the packets and
// "Enhanced". Without a card under the rule, the packets and "Enhanced" take
// the first line.
func (p *painter) bar() {
	draw.Draw(p.dst, image.Rect(p.s(barLeft), p.s(barRule), p.s(barRight), p.s(barRule+1.5)),
		image.NewUniform(rule), image.Point{}, draw.Src)

	face := p.fonts.face(p.fonts.text, barSize*p.k)
	base := p.s(barBase)

	if items := p.deck.items(); len(items) > 0 {
		if p.items(items) > 1 {
			base += p.s(itemLine)
		}
	} else {
		base = p.s(itemsMid) + capHeight(face)/2
	}

	left, right := p.s(barLeft), p.s(barRight)

	if p.deck.Enhanced() {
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

// items draws the cards under the rule on one line, or on two lines if one
// line does not fit them at itemOneMin. It returns the number of lines.
func (p *painter) items(items []item) int {
	gap := p.s(itemGap)
	if len(items) == 1 ||
		sum(p.itemWidths(items, itemOneMin))+gap*(len(items)-1) <= p.s(barRight-barLeft) {
		p.itemLine(items, itemsMid)

		return 1
	}

	h := (len(items) + 1) / 2
	p.itemLine(items[:h], itemsMid)
	p.itemLine(items[h:], itemsMid+itemLine)

	return 2
}

// itemLine draws cards on one line at mid. The text shrinks until every
// name fits, and the cards spread over the width with at most itemGapMx
// between them.
func (p *painter) itemLine(items []item, mid float64) {
	n := len(items)
	avail := p.s(barRight - barLeft)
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
// size.
func (p *painter) itemWidths(items []item, size float64) []int {
	num := p.fonts.face(p.fonts.bold, size*p.k)
	widths := make([]int, len(items))

	for i, it := range items {
		w := measure(p.fonts.textFace(it.c.Title, size*p.k), it.c.Title)

		for _, path := range []string{it.kind, it.typ} {
			if p.icon(path, rowIcon) != nil {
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
