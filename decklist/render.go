package decklist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"slices"
	"strings"
	"sync"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/draw"
	"golang.org/x/image/font/opentype"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/cardview"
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
	labelSize = cardSize
	labelIcon = 22.0

	qrTop    = 6.0
	qrRight  = 6.0
	qrSide   = 140.0
	qrRadius = 10.0

	colLeft  = 44.0
	colStep  = 376.0
	colWidth = 356.0

	headTop     = 110.0
	headIcon    = 34.0
	headSize    = 28.0
	headRule    = 151.0
	headRuleW   = 2.5
	rowsTop     = 158.0
	rowsBottom  = 600.0
	rowPitch    = 36.5
	rowIcon     = 20.0
	rowNumX     = 25.0
	rowTypeX    = 65.0
	rowNameX    = 90.0
	numSize     = 19.0
	cardSize    = 22.0
	cardMin     = 14.0
	pipSize     = 22.0
	pipGap      = 2.0
	markSize    = 18.0
	rowRightPad = 2.0
	minRows     = 12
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

// The marks of a special copy: the mark icon in the ink of the rarity
// icons, or a letter in a circle of that color if the bucket has no icon.
// An anomaly copy has no mark: its rarity icon shows it.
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
		muted,
		func(c Card) bool { return c.Maverick },
	},
	{
		"L",
		"mark/legacy.svg",
		muted,
		func(c Card) bool { return c.Legacy },
	},
	{
		"U",
		"mark/unique.svg",
		muted,
		func(c Card) bool { return c.Unique },
	},
}

// Renderer draws deck list images. It is safe for concurrent use.
type Renderer struct {
	icons    *Icons
	fallback []*opentype.Font
	// frames holds the frame of each size: a *image.RGBA by preview.Size.
	frames sync.Map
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

	p := &painter{
		dst:   r.canvas(size),
		k:     k,
		fonts: fs,
		deck:  d,
	}
	// The shift needs only the fonts. The badge size of the accolades
	// depends on it.
	p.shift = p.bottomShift()

	ic, err := r.load(ctx, d, k, accoladeBand(p.shift))
	if err != nil {
		return nil, err
	}

	p.icons = ic

	p.banner()
	p.columns()
	p.accolades()
	p.bar()

	if err := p.qr(); err != nil {
		return nil, err
	}

	return p.dst, nil
}

// jpegQuality is the quality of the JPEG. The texture is a photo: a PNG of
// the print size is about 2.6 MB, and this JPEG about 640 KB, with no
// visible loss. The encode is also about 3 times as fast.
const jpegQuality = 90

// JPEG draws d at size and encodes it as JPEG, for the link preview, the
// deck page and print.
func (r *Renderer) JPEG(ctx context.Context, d Deck, size preview.Size) ([]byte, error) {
	img, err := r.Render(ctx, d, size)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer

	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// iconSet is the icons of one render by path and size.
type iconSet map[drawKey]image.Image

func (s iconSet) get(path string, px int) image.Image { return s[drawKey{path, px}] }

// load gets the icons that d needs at once.
func (r *Renderer) load(ctx context.Context, d Deck, k, band float64) (iconSet, error) {
	want := map[drawKey]bool{}
	add := func(path string, px float64) {
		if path != "" {
			want[drawKey{path, px2(px, k)}] = true
		}
	}

	add(setPath(d.Set.Slug), labelIcon)

	for _, h := range d.Houses {
		add(headPath(h.Slug), headIcon)

		for _, c := range h.Cards {
			add(rarityPath(c), rowIcon)
			add(rarityFallback, rowIcon)

			for _, m := range marks {
				if m.has(c) {
					add(m.icon, markSize)
				}
			}

			add(typePath(c), rowIcon)

			for _, b := range c.Bonus {
				add(bonusPath(b), pipSize)
			}
		}
	}

	for _, it := range d.items() {
		add(it.kind, rowIcon)
		add(it.typ, rowIcon)
	}

	if n := len(d.Accolades); n > 0 {
		h := accoladeHeight(n, band)
		for _, a := range d.Accolades {
			add(accoladePath(a), h)
		}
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

// headPath is the round house icon of a house heading.
func headPath(slug string) string { return "house-circle/" + slug + ".webp" }

// rarityFallback is the rarity icon of a rarity without its own icon in the
// bucket, such as evil twin before its icon is there.
const rarityFallback = "rarity/special.svg"

// rarityPath returns the icon in the place of the rarity of a copy, by the
// row rule of the deck page (cardview.Row).
func rarityPath(c Card) string {
	return iconPath(c.row().LeadIcon())
}

// typePath returns the type icon of a copy, by the row rule of the deck
// page (cardview.Row).
func typePath(c Card) string {
	return iconPath(c.row().TypeIcon())
}

// iconPath returns the path of an icon under IconBase.
func iconPath(i cardview.Icon) string {
	return strings.TrimPrefix(kfui.PlainAsset(i.URL), IconBase)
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
	// shift is how far the rule and the lines under it move down
	// (bottomShift).
	shift float64
}

// s scales a layout length to pixels of the size.
func (p *painter) s(v float64) int { return int(v*p.k + 0.5) }

func (p *painter) icon(path string, px float64) image.Image {
	return p.icons.get(path, px2(px, p.k))
}

// backdrop is the dark color around the parchment panel if the texture
// does not decode.
var backdrop = mix(dark, neutral, 0.34)

// frame draws the textured backdrop and the parchment panel at a size. Every image
// of one size has the same frame, so the renderer draws it once.
func frame(w, h int, k float64) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	b := dst.Bounds()

	tex := texture(w, h)
	if !texturedBackdrop(dst, tex) {
		draw.Draw(dst, b, image.NewUniform(backdrop), image.Point{}, draw.Src)
	}

	in := panelInset * k
	fw, fh := float64(w), float64(h)

	fillRoundRect(dst, in, in, fw-in, fh-in, panelR*k, paperEdge)

	edge := 3 * k
	inner := image.NewRGBA(b)
	fillVertical(inner, paperTop, paperBottom)
	texturePaper(inner, tex)

	mask := image.NewAlpha(b)
	fillRoundRect(
		mask,
		in+edge,
		in+edge,
		fw-in-edge,
		fh-in-edge,
		(panelR-3)*k,
		color.Alpha{A: 0xff},
	)
	draw.DrawMask(dst, b, inner, image.Point{}, mask, image.Point{}, draw.Over)

	return dst
}

// canvas returns a new image of size with the frame drawn on it.
func (r *Renderer) canvas(size preview.Size) *image.RGBA {
	f, ok := r.frames.Load(size)
	if !ok {
		f, _ = r.frames.LoadOrStore(size, frame(size.W, size.H, float64(size.W)/baseW))
	}

	src, _ := f.(*image.RGBA)
	dst := image.NewRGBA(src.Rect)
	copy(dst.Pix, src.Pix)

	return dst
}

// Blank draws a deck list without a deck: the frame and the empty name
// plate. A page shows it while the deck list image of a deck loads.
func Blank(size preview.Size) *image.RGBA {
	k := float64(size.W) / baseW
	p := &painter{dst: frame(size.W, size.H, k), k: k}
	p.plate()
	p.sketch()

	return p.dst
}

// sketchNames are the lengths of the name lines of the blank list, as a
// share of the room of the name. They vary so that the lines read as text.
var sketchNames = []float64{
	0.62, 0.45, 0.8, 0.55, 0.7, 0.38, 0.66, 0.5, 0.74, 0.42, 0.58, 0.68,
}

// sketch draws grey bars in the place of the text of a deck list: the deck
// name, the label, three house heads and their card rows.
func (p *painter) sketch() {
	k := p.k
	bar := func(x0, y0, x1, h float64, c color.RGBA) {
		fillRoundRect(p.dst, x0*k, (y0-h/2)*k, x1*k, (y0+h/2)*k, h/2*k, c)
	}

	plateInk := mix(bannerFill, bannerEdge, 0.55)
	bar(bannerLeft+14, (bannerTop+bannerBottom)/2, bannerLeft+380, 16, plateInk)

	line := mix(rule, paperTop, 0.1)
	bar(bannerLeft, labelBase, bannerLeft+150, 12, line)

	rows := minRows

	for c := range 3 {
		x := colLeft + float64(c)*colStep
		mid := headTop + headIcon/2
		fillRoundRect(p.dst, x*k, headTop*k, (x+headIcon)*k, (headTop+headIcon)*k,
			headIcon/2*k, rule)
		bar(x+headIcon+10, mid, x+headIcon+10+150+float64(c)*30, 16, rule)
		bar(x, headRule+headRuleW/2, x+colWidth, headRuleW, rule)

		for r := range rows {
			y := rowsTop + rowPitch*(float64(r)+0.5)
			bar(x+rowNumX-2, y, x+rowNumX+28, 10, line)
			fillRoundRect(p.dst, (x+rowTypeX)*k, (y-rowIcon/2+2)*k, (x+rowTypeX+rowIcon-4)*k,
				(y+rowIcon/2-2)*k, (rowIcon/2-2)*k, line)

			room := colWidth - rowNameX - rowRightPad
			w := room * sketchNames[(r+c*5)%len(sketchNames)]
			bar(x+rowNameX, y, x+rowNameX+w, 12, line)
		}
	}
}

// plate draws the dark name plate at the top.
func (p *painter) plate() {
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
}

// banner draws the deck name on the dark plate at the top, and the "DECK
// LIST" label with the set icon under it.
func (p *painter) banner() {
	l, r := bannerLeft*p.k, bannerRight*p.k
	t, b := bannerTop*p.k, bannerBottom*p.k
	mid := (t + b) / 2

	p.plate()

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
		drawText(p.dst, s.face, s.text, x, base, white)
		x += measure(s.face, s.text)
	}

	p.setLabel()
}

// setLabel draws the set icon and name under the banner, at the left edge
// of the first house column, in the size and ink of the card names.
func (p *painter) setLabel() {
	if p.deck.Set.Name == "" {
		return
	}

	label := p.deck.Set.Name
	face := p.fonts.textFace(label, labelSize*p.k)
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

	drawText(p.dst, face, label, x, p.s(labelBase), ink)
}

// qr draws the QR code of the deck page in a parchment box at the top right,
// with the edge of the name plate.
// The box is as far from the right edge as from the top, and as large as
// it can be above the rule of the third house.
func (p *painter) qr() error {
	side := qrSide * p.k
	t := qrTop * p.k
	l := float64(p.dst.Bounds().Dx()) - qrRight*p.k - side
	e := 2 * p.k

	fillRoundRect(p.dst, l, t, l+side, t+side, qrRadius*p.k, bannerEdge)
	fillRoundRect(p.dst, l+e, t+e, l+side-e, t+side-e, (qrRadius-2)*p.k, qrBack)

	return drawQR(
		p.dst,
		image.Rect(int(l+e), int(t+e), int(l+side-e), int(t+side-e)),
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

	pitch := min(rowPitch, (rowsBottom-rowsTop)/float64(n))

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
	icon := p.icon(headPath(h.Slug), headIcon)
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

	drawIcon(p.dst, p.icon(typePath(c), rowIcon), p.s(x+rowTypeX), iy, muted)

	right := p.s(x + colWidth - rowRightPad)
	right = p.pips(c, right, mid)
	right = p.marks(c, right, mid)

	name := ink
	if c.highlight() {
		name = blue
	}

	nameX := p.s(x + rowNameX)
	ft := p.fonts.fitText(c.Title, cardSize*p.k, cardMin*p.k, right-nameX-p.s(4))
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

// marks draws the maverick, legacy and unique marks of c right to left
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
