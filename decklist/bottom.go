package decklist

import (
	"image"
	"slices"
	"strings"

	"golang.org/x/image/draw"
)

// The bottom of the image, under the rule: one line with the token
// creature and the cards outside the houses at the left, the packets, and
// "Enhanced" at the right. The rule and the line move down by bottomShift,
// so the line is at the bottom and the accolade band above the rule is
// tall.
const (
	barRule  = 698.0
	barLeft  = 44.0
	barRight = 1156.0
	itemsMid = 730.0
	// barBottom is the lowest baseline of the text under the rule.
	barBottom = 824.0
	barSize   = 19.0
	itemSize  = 20.0
	itemMin   = 13.0
	// itemOneMin is the size of the cards under the rule that the packets
	// leave room for. Below it, the packets text shrinks.
	itemOneMin = 16.0
	itemGap    = 22.0
	itemGapMx  = 56.0
	// itemIconGap is the space after an icon and after the number.
	itemIconGap = 5.0
	barGap      = 24.0
	// packetsMin is the smallest size of the packets text, as a part of
	// barSize.
	packetsMin = 0.7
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

// hasBar reports whether the deck shows a line under the rule.
func (d Deck) hasBar() bool {
	return len(d.items()) > 0 || len(d.Packets) > 0 || d.Enhanced()
}

// bottomShift returns how far the rule and the line under it move down, so
// that the line is at the bottom.
func (p *painter) bottomShift() float64 {
	if !p.deck.hasBar() {
		return barBottom - itemsMid
	}

	return barBottom - itemsMid - capHalf
}

// enhancedWidth returns the width in pixels of "Enhanced" and the space
// before it.
func (p *painter) enhancedWidth() int {
	return measure(p.fonts.face(p.fonts.bold, barSize*p.k), enhancedText) + p.s(barGap)
}

// packetsText returns the text of the Menagerie packets, or "".
func (d Deck) packetsText() string {
	if len(d.Packets) == 0 {
		return ""
	}

	names := make([]string, len(d.Packets))
	for i, pk := range d.Packets {
		names[i] = pk.Name
	}

	return "Packets: " + strings.Join(names, " · ")
}

// bar draws the rule and the line under it: the cards at the left, the
// packets in the middle of the image, and "Enhanced" at the right end. If
// the cards need more room, the packets move right. All of it moves down by
// p.shift.
func (p *painter) bar() {
	ruleY := barRule + p.shift
	draw.Draw(p.dst, image.Rect(p.s(barLeft), p.s(ruleY), p.s(barRight), p.s(ruleY+1.5)),
		image.NewUniform(rule), image.Point{}, draw.Src)

	mid := itemsMid + p.shift
	left, right := p.s(barLeft), p.s(barRight)

	if p.deck.Enhanced() {
		p.enhancedAt(mid)
		right -= p.enhancedWidth()
	}

	items := p.deck.items()
	text := p.deck.packetsText()

	if len(items) == 0 {
		if text != "" {
			p.packets(text, mid, left, right, true)
		}

		return
	}

	avail := right - left

	if text != "" {
		room := p.packetsRoom(text, items, avail)
		need := p.itemsNeed(items)
		x := min(max(p.dst.Bounds().Dx()/2-room/2, left+need+p.s(barGap)), right-room)
		p.packets(text, mid, x, x+room, false)
		avail = x - left - p.s(barGap)
	}

	p.itemLine(items, mid, avail)
}

// itemsNeed returns the width of the cards under the rule at itemOneMin,
// with the gaps.
func (p *painter) itemsNeed(items []item) int {
	return sum(p.itemWidths(items, itemOneMin)) + p.gapsWidth(items, p.s(itemGap))
}

// packetsRoom returns the width of the packets text on a line with items
// in avail pixels: its full width if the items fit next to it at
// itemOneMin, else less, but not less than the width at packetsMin.
func (p *painter) packetsRoom(text string, items []item, avail int) int {
	face := p.fonts.face(p.fonts.text, barSize*p.k)
	full := measure(face, text)
	least := measure(p.fonts.face(p.fonts.text, barSize*packetsMin*p.k), text)

	return max(min(full, avail-p.itemsNeed(items)-p.s(barGap)), least)
}

// packets draws the text of the Menagerie packets on the line at mid,
// between left and right: in the middle of the image if center, else at
// the right.
func (p *painter) packets(text string, mid float64, left, right int, center bool) {
	ft := p.fonts.fitText(text, barSize*p.k, barSize*packetsMin*p.k, right-left)
	w := measure(ft.face, ft.text)

	x := right - w
	if center {
		x = min(max(p.dst.Bounds().Dx()/2-w/2, left), right-w)
	}

	drawText(p.dst, ft.face, ft.text, x, p.s(mid)+capHeight(ft.face)/2, muted)
}

// enhancedAt draws "Enhanced" at the right end of the line at mid.
func (p *painter) enhancedAt(mid float64) {
	bold := p.fonts.face(p.fonts.bold, barSize*p.k)
	w := measure(bold, enhancedText)
	drawText(p.dst, bold, enhancedText, p.s(barRight)-w, p.s(mid)+capHeight(bold)/2, blue)
}

// itemLine draws cards on one line at mid, in avail pixels from the left.
// The text shrinks until every name fits, and the cards spread over the
// width with at most itemGapMx between them. The two prophecies of one
// card stay close, with a dot between them (paired).
func (p *painter) itemLine(items []item, mid float64, avail int) {
	gap := p.s(itemGap)
	size := itemSize

	var widths []int

	for {
		widths = p.itemWidths(items, size)
		if sum(widths)+p.gapsWidth(items, gap) <= avail || size <= itemMin {
			break
		}

		size = max(size*0.95, itemMin)
	}

	total := sum(widths)
	pairs := countPairs(items)

	if open := len(items) - 1 - pairs; open > 0 {
		gap = min(max((avail-total-pairs*p.s(itemGap))/open, gap), p.s(itemGapMx))
	}

	// At the smallest size the longest cards are cut to one width, so the
	// short cards keep their whole names.
	if gaps := p.gapsWidth(items, gap); total+gaps > avail {
		capWidths(widths, avail-gaps)
	}

	x := p.s(barLeft)
	dot := p.fonts.face(p.fonts.bold, size*p.k)

	for i, it := range items {
		p.item(it, x, x+widths[i], size, mid)
		x += widths[i]

		if paired(items, i) {
			w := p.s(itemGap)
			drawText(p.dst, dot, "·", x+w/2-measure(dot, "·")/2, p.s(mid)+capHeight(dot)/2, muted)
			x += w
		} else {
			x += gap
		}
	}
}

// prophecyKind is the icon path of a prophecy under the rule.
var prophecyKind = typePath("prophecy")

// paired reports whether the card i and the next card are the two
// prophecies of one card: the first and the second prophecy, or the third
// and the fourth, in the Master Vault order.
func paired(items []item, i int) bool {
	if i+1 >= len(items) || items[i].kind != prophecyKind || items[i+1].kind != prophecyKind {
		return false
	}

	k := 0
	for _, it := range items[:i] {
		if it.kind == prophecyKind {
			k++
		}
	}

	return k%2 == 0
}

// countPairs returns the number of prophecy pairs (paired) in items.
func countPairs(items []item) int {
	n := 0
	for i := range items {
		if paired(items, i) {
			n++
		}
	}

	return n
}

// gapsWidth returns the width of the gaps between the cards: gap between
// two cards, and itemGap in a prophecy pair.
func (p *painter) gapsWidth(items []item, gap int) int {
	if len(items) < 2 {
		return 0
	}

	pairs := countPairs(items)

	return pairs*p.s(itemGap) + (len(items)-1-pairs)*gap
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

// capWidths cuts the widths that are more than a cap, so that the sum is
// at most room. The cap is the largest that fits. The widths under it do
// not change.
func capWidths(widths []int, room int) {
	sorted := slices.Clone(widths)
	slices.Sort(sorted)

	limit, below := 0, 0

	for i, w := range sorted {
		rest := len(sorted) - i
		if below+w*rest > room {
			limit = max((room-below)/rest, 0)

			break
		}

		below += w
		limit = w
	}

	for i, w := range widths {
		widths[i] = min(w, limit)
	}
}
