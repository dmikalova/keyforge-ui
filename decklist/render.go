package decklist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"slices"
	"strings"
	"sync"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/draw"
	"golang.org/x/image/font/opentype"
)

// The layout, in pixels of the 1200×630 image. Render scales it to the size.
const (
	baseW = 1200.0

	panelInset = 18.0
	panelR     = 18.0

	bannerTop    = 8.0
	bannerBottom = 66.0
	bannerLeft   = 46.0
	bannerRight  = 720.0
	bannerTip    = 24.0
	nameSize     = 40.0
	nameMin      = 22.0

	labelBase = 95.0
	labelSize = 17.0
	labelIcon = 20.0

	qrLeft   = 1064.0
	qrTop    = 6.0
	qrSide   = 112.0
	qrRadius = 10.0

	colLeft  = 44.0
	colStep  = 376.0
	colWidth = 356.0

	headTop      = 110.0
	headIcon     = 34.0
	headSize     = 28.0
	headRule     = 151.0
	headRuleW    = 2.5
	rowsTop      = 156.0
	rowsBottom   = 560.0
	rowPitch     = 33.5
	rowIcon      = 18.0
	rowNumX      = 24.0
	rowTypeX     = 70.0
	rowNameX     = 94.0
	numSize      = 18.0
	cardSize     = 20.0
	cardMin      = 16.0
	pipSize      = 20.0
	pipGap       = 2.0
	markSize     = 17.0
	rowRightPad  = 2.0
	minRows      = 12
	barRule      = 566.0
	barBase      = 596.0
	barSize      = 18.0
	barLeft      = 44.0
	barRight     = 1156.0
	enhancedText = "Enhanced"
	barGap       = 24.0
	extrasTop    = 528.0
	extrasSize   = 16.0
)

// The colors of the card frame. The panel is parchment, the ink is dark,
// and the highlight is the blue of the printed deck list.
var (
	paperTop    = color.RGBA{0xf2, 0xed, 0xe1, 0xff}
	paperBottom = color.RGBA{0xdf, 0xd7, 0xc4, 0xff}
	paperEdge   = color.RGBA{0x55, 0x4e, 0x42, 0xff}
	ink         = color.RGBA{0x22, 0x1f, 0x1a, 0xff}
	muted       = color.RGBA{0x4a, 0x44, 0x3a, 0xff}
	rule        = color.RGBA{0xb1, 0xa8, 0x93, 0xff}
	blue        = color.RGBA{0x0a, 0x64, 0x8e, 0xff}
	bannerFill  = color.RGBA{0x37, 0x34, 0x2f, 0xff}
	bannerEdge  = color.RGBA{0x9a, 0x91, 0x7e, 0xff}
	white       = color.RGBA{0xff, 0xff, 0xff, 0xff}
	dark        = color.RGBA{0x14, 0x12, 0x10, 0xff}
	neutral     = color.RGBA{0x6b, 0x62, 0x52, 0xff}
)

// The marks of a special copy: the mark icon in a color, or a letter in a
// colored circle if the bucket has no icon.
var marks = []struct {
	letter string
	// icon is the mark icon in the bucket, or "" for the letter only.
	icon string
	fill color.RGBA
	has  func(Card) bool
}{
	{
		"M",
		"mark/maverick.svg",
		color.RGBA{0x5b, 0x4a, 0x9e, 0xff},
		func(c Card) bool { return c.Maverick },
	},
	{
		"L",
		"mark/legacy.svg",
		color.RGBA{0x8a, 0x5a, 0x1c, 0xff},
		func(c Card) bool { return c.Legacy },
	},
	{
		"A",
		"rarity/anomaly.svg",
		color.RGBA{0x1d, 0x7a, 0x6e, 0xff},
		func(c Card) bool { return c.Anomaly },
	},
}

// Renderer draws deck list images. It is safe for concurrent use.
type Renderer struct {
	icons    *Icons
	fallback []*opentype.Font
}

// New returns a renderer that gets its icons from icons. The fallback fonts
// draw a deck name in a script that Teuton Fett and Inter do not have, such
// as Chinese. A deck name that no font can draw shows as "Deck" and the
// start of the deck ID.
func New(icons *Icons, fallback ...*opentype.Font) *Renderer {
	return &Renderer{icons: icons, fallback: fallback}
}

// Render draws d at size. It fails if an icon does not load, other than a
// missing icon, which the image leaves out.
func (r *Renderer) Render(ctx context.Context, d Deck, size preview.Size) (*image.RGBA, error) {
	fs, err := newFonts(r.fallback...)
	if err != nil {
		return nil, err
	}

	k := float64(size.W) / baseW

	ic, err := r.load(ctx, d, k)
	if err != nil {
		return nil, err
	}

	p := &painter{
		dst:   image.NewRGBA(image.Rect(0, 0, size.W, size.H)),
		k:     k,
		fonts: fs,
		icons: ic,
		deck:  d,
	}

	p.background()
	p.banner()
	p.columns()
	p.extras()
	p.bar()

	if err := p.qr(); err != nil {
		return nil, err
	}

	return p.dst, nil
}

// JPEG draws d at size and encodes it in at most limit bytes.
func (r *Renderer) JPEG(ctx context.Context, d Deck, size preview.Size, limit int) ([]byte, error) {
	img, err := r.Render(ctx, d, size)
	if err != nil {
		return nil, err
	}

	return preview.JPEG(img, limit)
}

// PNG draws d at size and encodes it as PNG, for print.
func (r *Renderer) PNG(ctx context.Context, d Deck, size preview.Size) ([]byte, error) {
	img, err := r.Render(ctx, d, size)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer

	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// iconSet is the icons of one render by path and size.
type iconSet map[drawKey]image.Image

func (s iconSet) get(path string, px int) image.Image { return s[drawKey{path, px}] }

// load gets the icons that d needs at once.
func (r *Renderer) load(ctx context.Context, d Deck, k float64) (iconSet, error) {
	want := map[drawKey]bool{}
	add := func(path string, px float64) {
		if path != "" {
			want[drawKey{path, px2(px, k)}] = true
		}
	}

	add(setPath(d.Set.Slug), labelIcon)

	for _, h := range d.Houses {
		add(housePath(h.Slug), headIcon)

		for _, c := range h.Cards {
			add(rarityPath(c), rowIcon)
			add(rarityFallback, rowIcon)

			for _, m := range marks {
				if m.has(c) {
					add(m.icon, markSize)
				}
			}

			add(typePath(c.Type), rowIcon)

			for _, b := range c.Bonus {
				add(bonusPath(b), pipSize)
			}
		}
	}

	if d.Token != nil {
		add(typePath(d.Token.Type), rowIcon)
	}

	for _, c := range d.Extras {
		add(typePath(c.Type), rowIcon)
	}

	out := iconSet{}

	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		errs []error
	)

	for key := range want {
		wg.Go(func() {
			img, err := r.icons.icon(ctx, key.path, key.px)

			mu.Lock()
			defer mu.Unlock()

			switch {
			case errors.Is(err, ErrNoIcon):
			case err != nil:
				errs = append(errs, err)
			default:
				out[key] = img
			}
		})
	}

	wg.Wait()

	return out, errors.Join(errs...)
}

// px2 returns a layout length in whole pixels of the size.
func px2(v, k float64) int { return max(int(v*k+0.5), 1) }

func setPath(slug string) string {
	if slug == "" {
		return ""
	}

	return "set/" + slug + ".svg"
}

func housePath(slug string) string { return "house/" + slug + ".webp" }

// rarityFallback is the rarity icon of a rarity without its own icon in the
// bucket, such as evil twin before its icon is there.
const rarityFallback = "rarity/special.svg"

// rarityPath returns the rarity icon of a copy. An anomaly copy shows the
// anomaly rarity, and the rarities of fixed and variant cards show special.
func rarityPath(c Card) string {
	r := strings.ToLower(c.Rarity)

	switch {
	case c.Anomaly:
		r = "anomaly"
	case r == "fixed" || r == "variant":
		r = "special"
	case r == "evil twin":
		r = "eviltwin"
	case r == "":
		return ""
	}

	return "rarity/" + r + ".svg"
}

// typePath returns the type icon: "token creature" is "tokencreature".
func typePath(t string) string {
	t = strings.ReplaceAll(strings.ToLower(t), " ", "")
	if t == "" {
		return ""
	}

	return "type/" + t + ".svg"
}

// bonusPath returns the icon of a bonus: the full-color bonus icon, or the
// house icon of a house bonus.
func bonusPath(b string) string {
	b = strings.ToLower(b)

	switch b {
	case "amber":
		b = "aember"
	case "aember", "capture", "damage", "draw", "discard", "power":
	default:
		return housePath(strings.NewReplacer(" ", "", "-", "").Replace(b))
	}

	return "bonus/" + b + ".webp"
}

// painter draws one image.
type painter struct {
	dst   *image.RGBA
	k     float64
	fonts *fontSet
	icons iconSet
	deck  Deck
}

// s scales a layout length to pixels of the size.
func (p *painter) s(v float64) int { return int(v*p.k + 0.5) }

func (p *painter) icon(path string, px float64) image.Image {
	return p.icons.get(path, px2(px, p.k))
}

// background fills the image with the house colors, dark, and draws the
// parchment panel.
func (p *painter) background() {
	b := p.dst.Bounds()
	cs := houseShades(p.deck.Houses)

	for x := range b.Dx() {
		t := float64(x) / float64(max(b.Dx()-1, 1)) * float64(len(cs)-1)
		i := min(int(t), len(cs)-2)
		c := mix(cs[i], cs[i+1], t-float64(i))
		draw.Draw(
			p.dst,
			image.Rect(x, 0, x+1, b.Dy()),
			image.NewUniform(c),
			image.Point{},
			draw.Src,
		)
	}

	in := panelInset * p.k
	w, h := float64(b.Dx()), float64(b.Dy())

	shadow := color.RGBA{0, 0, 0, 0x60}
	fillRoundRect(p.dst, in+3*p.k, in+5*p.k, w-in+3*p.k, h-in+5*p.k, panelR*p.k, shadow)
	fillRoundRect(p.dst, in, in, w-in, h-in, panelR*p.k, paperEdge)

	edge := 3 * p.k
	inner := image.NewRGBA(b)
	fillVertical(inner, paperTop, paperBottom)

	mask := image.NewAlpha(b)
	fillRoundRect(
		mask,
		in+edge,
		in+edge,
		w-in-edge,
		h-in-edge,
		(panelR-3)*p.k,
		color.Alpha{A: 0xff},
	)
	draw.DrawMask(p.dst, b, inner, image.Point{}, mask, image.Point{}, draw.Over)
}

// houseShades returns the dark background colors of the houses, left to
// right. A deck without house colors gets a neutral dark.
func houseShades(hs []House) []color.RGBA {
	var out []color.RGBA

	for _, h := range hs {
		out = append(out, mix(dark, houseColor(h.Slug), 0.34))
	}

	for len(out) < 2 {
		out = append(out, mix(dark, neutral, 0.34))
	}

	return out
}

// banner draws the deck name on the dark plate at the top, and the "DECK
// LIST" label with the set icon under it.
func (p *painter) banner() {
	l, r := bannerLeft*p.k, bannerRight*p.k
	t, b := bannerTop*p.k, bannerBottom*p.k
	tip := bannerTip * p.k
	mid := (t + b) / 2
	e := 2.5 * p.k

	fillPolygon(p.dst, bannerEdge, [][2]float64{
		{l, t}, {r, t}, {r + tip, mid}, {r, b}, {l, b}, {l - tip, mid},
	})
	fillPolygon(p.dst, bannerFill, [][2]float64{
		{l + e, t + e}, {r - e*0.4, t + e}, {r + tip - e*1.6, mid},
		{r - e*0.4, b - e}, {l + e, b - e}, {l - tip + e*1.6, mid},
	})

	spans, ok := p.fonts.nameSpans(p.deck.Name)
	if !ok {
		name := "Deck " + strings.ToUpper(strings.SplitN(p.deck.ID, "-", 2)[0])
		spans = []span{{font: p.fonts.heading, scale: p.fonts.headingScale, text: name}}
	}

	spans, w := p.fonts.fitSpans(spans, nameSize*p.k, nameMin*p.k, int(r-l-8*p.k))
	cx := (l + r) / 2

	capH := 0
	for _, s := range spans {
		capH = max(capH, capHeight(s.face))
	}

	base := int(mid) + capH/2
	x := int(cx) - w/2

	for _, s := range spans {
		drawText(p.dst, s.face, s.text, x+p.s(1), base+p.s(2), color.RGBA{0, 0, 0, 0xa0})
		drawText(p.dst, s.face, s.text, x, base, white)
		x += measure(s.face, s.text)
	}

	p.setLabel()
}

// setLabel draws the set icon and name under the banner, at the left edge
// of the first house column.
func (p *painter) setLabel() {
	if p.deck.Set.Name == "" {
		return
	}

	face := p.fonts.face(p.fonts.text, labelSize*p.k)
	x := p.s(colLeft)

	if icon := p.icon(setPath(p.deck.Set.Slug), labelIcon); icon != nil {
		drawIcon(
			p.dst,
			icon,
			x,
			p.s(labelBase)-capHeight(face)/2-p.s(labelIcon)/2,
			muted,
		)
		x += p.s(labelIcon) + p.s(6)
	}

	drawText(p.dst, face, strings.ToUpper(p.deck.Set.Name), x, p.s(labelBase), muted)
}

// qr draws the QR code of the deck page in a white box at the top right.
func (p *painter) qr() error {
	l, t, side := qrLeft*p.k, qrTop*p.k, qrSide*p.k
	e := 2 * p.k

	fillRoundRect(
		p.dst,
		l+2*p.k,
		t+3*p.k,
		l+side+2*p.k,
		t+side+3*p.k,
		qrRadius*p.k,
		color.RGBA{0, 0, 0, 0x50},
	)
	fillRoundRect(p.dst, l, t, l+side, t+side, qrRadius*p.k, paperEdge)
	fillRoundRect(p.dst, l+e, t+e, l+side-e, t+side-e, (qrRadius-2)*p.k, white)

	pad := 4 * p.k

	return drawQR(
		p.dst,
		image.Rect(int(l+pad), int(t+pad), int(l+side-pad), int(t+side-pad)),
		p.deck.URL(),
	)
}

// rows returns the number of rows of a column: 12, or more for a house
// with more cards. The row pitch shrinks to fit them.
func (p *painter) rows() int {
	n := minRows
	for _, h := range p.deck.Houses {
		n = max(n, len(h.Cards))
	}

	return n
}

// columns draws the houses, one column each.
func (p *painter) columns() {
	n := p.rows()

	bottom := rowsBottom
	if len(p.deck.Extras) > 0 {
		bottom = extrasTop
	}

	pitch := min(rowPitch, (bottom-rowsTop)/float64(n))

	for i, h := range p.deck.Houses {
		if i >= 3 {
			break
		}

		x := colLeft + float64(i)*colStep
		p.houseHead(h, x)

		for j, c := range h.Cards {
			p.row(c, x, rowsTop+float64(j)*pitch, pitch)
		}
	}
}

// houseHead draws the house icon, the house name and the rule under them.
func (p *painter) houseHead(h House, x float64) {
	icon := p.icon(housePath(h.Slug), headIcon)
	drawIcon(p.dst, icon, p.s(x), p.s(headTop), ink)

	f, scale := p.fonts.headingFont(h.Name)
	if f == nil {
		f, scale = p.fonts.bold, 1
	}
	tx := x + headIcon + 8
	ft := p.fonts.fit(f, h.Name, headSize*scale*p.k, headSize*0.7*scale*p.k, p.s(colWidth-(tx-x)))
	base := p.s(headTop+headIcon/2) + capHeight(ft.face)/2
	drawText(p.dst, ft.face, ft.text, p.s(tx), base, ink)

	c := houseInk(h.Slug)
	draw.Draw(p.dst, image.Rect(p.s(x), p.s(headRule), p.s(x+colWidth), p.s(headRule+headRuleW)),
		image.NewUniform(c), image.Point{}, draw.Src)
}

// row draws one card: the rarity, the number, the type, the name, and at
// the right the marks and the bonus icons.
func (p *painter) row(c Card, x, top, pitch float64) {
	mid := top + pitch/2
	iy := p.s(mid - rowIcon/2)

	rarity := p.icon(rarityPath(c), rowIcon)
	if rarity == nil {
		rarity = p.icon(rarityFallback, rowIcon)
	}

	drawIcon(p.dst, rarity, p.s(x), iy, muted)

	numFace := p.fonts.face(p.fonts.bold, numSize*p.k)
	base := p.s(mid) + capHeight(numFace)/2
	nf := p.fonts.fit(p.fonts.bold, c.Number, numSize*p.k, numSize*0.7*p.k, p.s(rowTypeX-rowNumX-3))
	drawText(p.dst, nf.face, nf.text, p.s(x+rowNumX), base, ink)

	drawIcon(p.dst, p.icon(typePath(c.Type), rowIcon), p.s(x+rowTypeX), iy, muted)

	right := p.s(x + colWidth - rowRightPad)
	right = p.pips(c, right, mid)
	right = p.marks(c, right, mid)

	name := ink
	if c.highlight() {
		name = blue
	}

	nameX := p.s(x + rowNameX)
	ft := p.fonts.fit(p.fonts.text, c.Title, cardSize*p.k, cardMin*p.k, right-nameX-p.s(4))
	drawText(p.dst, ft.face, ft.text, nameX, base, name)
}

// pips draws the bonus icons of c right to left from right, and returns the
// x left of them.
func (p *painter) pips(c Card, right int, mid float64) int {
	for _, v := range slices.Backward(c.Bonus) {
		icon := p.icon(bonusPath(v), pipSize)
		if icon == nil {
			continue
		}

		right -= p.s(pipSize)
		drawIcon(p.dst, icon, right, p.s(mid-pipSize/2), ink)
		right -= p.s(pipGap)
	}

	return right
}

// marks draws the maverick, legacy and anomaly marks of c right to left
// from right, and returns the x left of them.
func (p *painter) marks(c Card, right int, mid float64) int {
	face := p.fonts.face(p.fonts.bold, markSize*0.68*p.k)

	for _, m := range slices.Backward(marks) {

		if !m.has(c) {
			continue
		}

		d := markSize * p.k
		x := float64(right) - d
		y := mid*p.k - d/2

		if icon := p.icon(m.icon, markSize); icon != nil {
			drawIcon(p.dst, icon, int(x), int(y), m.fill)
			right = int(x) - p.s(pipGap)

			continue
		}

		fillRoundRect(p.dst, x, y, x+d, y+d, d/2, m.fill)

		w := measure(face, m.letter)
		drawText(p.dst, face, m.letter, int(x+d/2)-w/2, int(mid*p.k)+capHeight(face)/2, white)

		right = int(x) - p.s(pipGap)
	}

	return right
}

// bar draws the bottom bar: the token creature at the left, the packets in
// the middle, and "Enhanced" at the right.
func (p *painter) bar() {
	draw.Draw(p.dst, image.Rect(p.s(barLeft), p.s(barRule), p.s(barRight), p.s(barRule+1.5)),
		image.NewUniform(rule), image.Point{}, draw.Src)

	face := p.fonts.face(p.fonts.text, barSize*p.k)
	base := p.s(barBase)
	mid := float64(base-capHeight(face)/2) / p.k

	left, right := p.s(barLeft), p.s(barRight)

	if p.deck.Enhanced() {
		bold := p.fonts.face(p.fonts.bold, barSize*p.k)
		w := measure(bold, enhancedText)
		drawText(p.dst, bold, enhancedText, right-w, base, blue)
		right -= w + p.s(barGap)
	}

	if t := p.deck.Token; t != nil {
		left = p.token(*t, base, mid) + p.s(barGap)
	}

	p.packets(base, left, right)
}

// packets draws the Menagerie packets of the deck in the middle of the bar,
// between the token creature and "Enhanced" (left and right). A likely
// packet ends with a question mark.
func (p *painter) packets(base, left, right int) {
	if len(p.deck.Packets) == 0 {
		return
	}

	names := make([]string, len(p.deck.Packets))
	for i, pk := range p.deck.Packets {
		names[i] = pk.Name
		if pk.Likely {
			names[i] += "?"
		}
	}

	text := "Packets: " + strings.Join(names, " · ")
	ft := p.fonts.fit(p.fonts.text, text, barSize*p.k, barSize*0.7*p.k, right-left)
	w := measure(ft.face, ft.text)
	// Center the text on the image, but keep it between left and right.
	x := min(max(p.dst.Bounds().Dx()/2-w/2, left), right-w)
	drawText(p.dst, ft.face, ft.text, x, base, muted)
}

// token draws the token creature at the left of the bar: its type icon,
// number and name. It returns the x right of the name.
func (p *painter) token(t Card, base int, mid float64) int {
	x := p.s(barLeft)

	if icon := p.icon(typePath(t.Type), rowIcon); icon != nil {
		drawIcon(p.dst, icon, x, p.s(mid-rowIcon/2), muted)
		x += p.s(rowIcon + 6)
	}

	if t.Number != "" {
		bold := p.fonts.face(p.fonts.bold, numSize*p.k)
		drawText(p.dst, bold, t.Number, x, base, ink)
		x += measure(bold, t.Number) + p.s(6)
	}

	ft := p.fonts.fit(p.fonts.text, t.Title, barSize*p.k, barSize*0.8*p.k, p.s(330))
	drawText(p.dst, ft.face, ft.text, x, base, ink)

	return x + measure(ft.face, ft.text)
}

// extras draws the cards outside the houses in a compact row above the
// bottom bar: the type icon, the number and the name of each, in cells of
// equal width.
func (p *painter) extras() {
	n := len(p.deck.Extras)
	if n == 0 {
		return
	}

	cell := (barRight - barLeft) / float64(n)
	mid := (extrasTop + barRule) / 2
	num := p.fonts.face(p.fonts.bold, extrasSize*p.k)
	base := p.s(mid) + capHeight(num)/2

	for i, c := range p.deck.Extras {
		x := barLeft + float64(i)*cell
		end := p.s(x + cell - 10)
		tx := p.s(x)

		if icon := p.icon(typePath(c.Type), rowIcon); icon != nil {
			drawIcon(p.dst, icon, tx, p.s(mid-rowIcon/2), muted)
			tx += p.s(rowIcon + 5)
		}

		if c.Number != "" {
			drawText(p.dst, num, c.Number, tx, base, ink)
			tx += measure(num, c.Number) + p.s(5)
		}

		ft := p.fonts.fit(p.fonts.text, c.Title, extrasSize*p.k, extrasSize*0.9*p.k, end-tx)
		drawText(p.dst, ft.face, ft.text, tx, base, ink)
	}
}

// Version returns the version of the image of d: the hash of the deck, the
// layout and the icon set of the last Icons.Warm. Put it in the image URL.
func (r *Renderer) Version(d Deck) string {
	iv := r.icons.Version()
	if iv == "" {
		return d.Version()
	}

	sum := sha256.Sum256([]byte(d.Version() + "/" + iv))

	return hex.EncodeToString(sum[:5])
}
