package decklist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/font/opentype"

	kfui "github.com/dmikalova/keyforge-ui"
)

// fakeSource serves a circle for every SVG and a colored square for every
// raster icon. It has no "house/elders.webp", and it counts the gets.
type fakeSource struct{ gets atomic.Int64 }

func (f *fakeSource) get(_ context.Context, path string) ([]byte, error) {
	f.gets.Add(1)

	switch {
	case strings.Contains(path, "elders"):
		return nil, fmt.Errorf("%w: %s", ErrNoIcon, path)
	case strings.HasSuffix(path, ".svg"):
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
			`<circle cx="12" cy="12" r="9" fill="currentColor"/></svg>`), nil
	}

	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range img.Pix {
		img.Pix[i] = 0xc0
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// sample is a deck like the printed deck list, with long names, specials
// and bonus icons.
func sample() Deck {
	house := func(slug, name string, first int) House {
		h := House{Slug: slug, Name: name}
		for i := range 12 {
			h.Cards = append(h.Cards, Card{
				Number: fmt.Sprintf("%03d", first+i*3),
				Title:  "Card " + name + " " + strconv.Itoa(i),
				Rarity: []string{"Common", "Uncommon", "Rare", "Special"}[i%4],
				Type:   []string{"creature", "action", "artifact", "upgrade"}[i%4],
			})
		}

		return h
	}

	d := Deck{
		ID:   "8a2d7ae7-0b1c-4c3a-9f1e-1f2a3b4c5d6e",
		Name: "Lt. Lastbud al-Qais",
		Set:  Set{Slug: "windsofexchange", Name: "Winds of Exchange"},
		Houses: []House{
			house("ekwidon", "Ekwidon", 72),
			house("mars", "Mars", 131),
			house("sanctum", "Sanctum", 186),
		},
		Token: &Card{Number: "110", Title: "Merchant", Rarity: "Token Creature", Type: "creature"},
	}

	d.Houses[0].Cards[0].Title = "Transitory Philosopher of the Very Long Name, the Unending"
	d.Houses[0].Cards[1].Maverick = true
	d.Houses[1].Cards[2].Legacy = true
	d.Houses[1].Cards[3].Anomaly = true
	d.Houses[1].Cards[4].Rarity = "Skybeast"
	d.Houses[2].Cards[4].Bonus = []string{"amber", "capture", "damage", "draw"}
	d.Houses[2].Cards[4].Enhanced = true
	d.Houses[2].Cards[4].Title = "Katerina the Summoner of Many Things"

	return d
}

func render(t *testing.T, d Deck, size preview.Size) *image.RGBA {
	t.Helper()

	src := &fakeSource{}

	img, err := New(NewIcons(src.get)).Render(t.Context(), d, size)
	if err != nil {
		t.Fatal(err)
	}

	return img
}

func TestRenderSizes(t *testing.T) {
	for _, size := range []preview.Size{OG, Print} {
		img := render(t, sample(), size)
		if b := img.Bounds(); b.Dx() != size.W || b.Dy() != size.H {
			t.Errorf("size %v: got %v", size, b)
		}
	}
}

// TestRowsPerHouse checks the 12 rows of a column: each row has ink, and
// the space under the 12th row stays empty up to the bar.
func TestRowsPerHouse(t *testing.T) {
	d := sample()
	img := render(t, d, OG)

	for col := range 3 {
		x := colLeft + float64(col)*colStep

		for row := range 12 {
			top := rowsTop + float64(row)*rowPitch
			r := image.Rect(int(x), int(top), int(x+colWidth), int(top+rowPitch))

			if inkIn(img, r) == 0 {
				t.Errorf("column %d row %d has no ink", col, row)
			}
		}

		gap := image.Rect(int(x), int(rowsTop+12*rowPitch)+2, int(x+colWidth), int(barRule)-2)
		if n := inkIn(img, gap); n > 0 {
			t.Errorf("column %d has %d ink pixels under row 12", col, n)
		}
	}
}

// TestColumnsFit checks that no row draws past its column: the gap between
// two columns stays empty in the rows.
func TestColumnsFit(t *testing.T) {
	d := sample()
	for i := range d.Houses {
		for j := range d.Houses[i].Cards {
			d.Houses[i].Cards[j].Title = strings.Repeat("Wide Name ", 6)
			d.Houses[i].Cards[j].Maverick = true
			d.Houses[i].Cards[j].Legacy = true
			d.Houses[i].Cards[j].Unique = true
			d.Houses[i].Cards[j].Bonus = []string{"aember", "aember", "draw"}
		}
	}

	img := render(t, d, OG)

	for col := range 2 {
		x := colLeft + float64(col)*colStep + colWidth
		gap := image.Rect(
			int(x)+1,
			int(rowsTop),
			int(colLeft+float64(col+1)*colStep)-1,
			int(rowsBottom),
		)

		if n := inkIn(img, gap); n > 0 {
			t.Errorf("the gap right of column %d has %d ink pixels", col, n)
		}
	}
}

func TestFitShrinksThenCuts(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	short := fs.fit(fs.text, "Myx", cardSize, cardMin, 200)
	if short.text != "Myx" || short.face.Metrics().Height.Ceil() < 20 {
		t.Errorf("a short name changed: %q", short.text)
	}

	mid := fs.fit(fs.text, "Transitory Philosopher", cardSize, cardMin, 200)
	if mid.text != "Transitory Philosopher" {
		t.Errorf("a name that fits when smaller was cut: %q", mid.text)
	}

	long := fs.fit(fs.text, strings.Repeat("Philosopher ", 6), cardSize, cardMin, 200)
	if !strings.HasSuffix(long.text, "…") || measure(long.face, long.text) > 200 {
		t.Errorf("a long name is not cut to fit: %q", long.text)
	}
}

// TestBonusIcons checks that an enhanced card draws its icons at the right
// end of its row, and that a card without them leaves the end empty.
func TestBonusIcons(t *testing.T) {
	d := sample()
	img := render(t, d, OG)

	x := colLeft + 2*colStep + colWidth - rowRightPad
	pip := func(row int) image.Rectangle {
		top := rowsTop + float64(row)*rowPitch

		return image.Rect(int(x-4*(pipSize+pipGap)), int(top+4), int(x), int(top+rowPitch-4))
	}

	if n := inkIn(img, pip(4)); n < 200 {
		t.Errorf("the enhanced row has %d icon pixels", n)
	}

	// Right of the name of a plain row, the row is empty.
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	name := d.Houses[2].Cards[5].Title
	ft := fs.fitText(name, cardSize, cardMin, int(colWidth-rowNameX))
	end := colLeft + 2*colStep + rowNameX + float64(measure(ft.face, ft.text)) + 2
	plain := pip(5)
	plain.Min.X = max(plain.Min.X, int(end))

	if n := inkIn(img, plain); n > 0 {
		t.Errorf("a plain row has %d pixels right of its name", n)
	}
}

func TestEncodedSizes(t *testing.T) {
	r := New(NewIcons((&fakeSource{}).get))

	pr, err := r.JPEG(t.Context(), sample(), Print)
	if err != nil {
		t.Fatal(err)
	}

	if len(pr) < 100<<10 || len(pr) > 1<<20 {
		t.Errorf("print JPEG is %d bytes", len(pr))
	}
}

func TestIconsCache(t *testing.T) {
	src := &fakeSource{}
	r := New(NewIcons(src.get))

	for range 3 {
		if _, err := r.Render(t.Context(), sample(), OG); err != nil {
			t.Fatal(err)
		}
	}

	first := src.gets.Load()

	if _, err := r.Render(t.Context(), sample(), Print); err != nil {
		t.Fatal(err)
	}

	if src.gets.Load() != first {
		t.Errorf("a new size got the icons again: %d gets, then %d", first, src.gets.Load())
	}
}

func TestMissingIcon(t *testing.T) {
	d := sample()
	d.Houses[0].Slug = "elders"

	render(t, d, OG)
}

func TestVersion(t *testing.T) {
	a, b := sample(), sample()
	if a.Version() != b.Version() {
		t.Error("the version of one deck changed")
	}

	b.Houses[0].Cards[3].Bonus = []string{"draw"}
	if a.Version() == b.Version() {
		t.Error("the version did not change with a bonus icon")
	}

	if !b.Enhanced() || (Deck{}).Enhanced() {
		t.Error("Enhanced is wrong")
	}
}

// inkIn counts the pixels in r that differ from the blank frame: the ink
// of text and icons.
func inkIn(img *image.RGBA, r image.Rectangle) int {
	n := 0
	blank := blankFrame(img.Bounds().Dx(), img.Bounds().Dy())

	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if far(img.RGBAAt(x, y), blank.RGBAAt(x, y)) {
				n++
			}
		}
	}

	return n
}

func far(a, b color.RGBA) bool {
	d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }

	return d(a.R, b.R)+d(a.G, b.G)+d(a.B, b.B) > 60
}

// TestWriteSamples writes sample images with the real icons of the public
// bucket to $DECKLIST_OUT, for a person to look at.
func TestWriteSamples(t *testing.T) {
	out := os.Getenv("DECKLIST_OUT")
	if out == "" {
		t.Skip("set DECKLIST_OUT to write the samples")
	}

	client := &http.Client{Timeout: 30 * time.Second}

	fonts, err := FetchFonts(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}

	r := New(NewIcons(BucketSource(client)), fonts...)

	d := sample()
	d.Extras = extras()
	d.Packets = []Packet{{Name: "Verokter's Theorem"}, {Name: "Molluscaller"}}
	d.Accolades = []Accolade{
		{Name: "Treasure Deck Vietnam 2026", Image: AccoladeBase + "TDVN2026.webp"},
	}

	cjk := sample()
	cjk.Accolades = slices.Repeat(
		[]Accolade{{Name: "TD", Image: AccoladeBase + "TDVN2026.webp"}},
		5,
	)
	cjk.Name = "“山賊伯爵”特爾奇·瑪律科姆 Ü"

	kr := sample()
	kr.Name = "용감한 기사 엘리자베스"
	kr.Accolades = slices.Repeat(
		[]Accolade{{Name: "TD", Image: AccoladeBase + "TDVN2026.webp"}},
		40,
	)

	out2 := map[string][]byte{}

	for name, dk := range map[string]Deck{"sample-og.jpg": d, "sample-cjk.jpg": cjk, "sample-kr.jpg": kr} {
		b, err := r.JPEG(t.Context(), dk, OG)
		if err != nil {
			t.Fatal(err)
		}

		out2[name] = b
	}

	pr, err := r.JPEG(t.Context(), d, Print)
	if err != nil {
		t.Fatal(err)
	}

	out2["sample-print.jpg"] = pr

	for name, b := range out2 {
		if err := os.WriteFile(filepath.Join(out, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestNameFonts checks the font choice of a deck name: Teuton Fett for a
// Latin or a Vietnamese name, and none for Chinese.
func TestNameFonts(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	if f, _ := fs.headingFont("Lt. Lastbud al-Qais"); f != fs.heading {
		t.Error("a Latin name does not use Teuton Fett")
	}

	for _, name := range []string{"Tiên Càng Đi Đày Càng Dễ Cháy", "Người Bắt Chó Liếng Vạn Gỗ"} {
		if f, _ := fs.headingFont(name); f != fs.heading {
			t.Errorf("the Vietnamese name %q does not use Teuton Fett", name)
		}
	}

	if f, _ := fs.headingFont("来自原野的尤兰达·奎恩"); f != nil {
		t.Error("a font without Chinese letters was picked for a Chinese name")
	}

	d := sample()
	d.Name = "来自原野的尤兰达·奎恩"
	img := render(t, d, OG)

	if n := inkIn(
		img,
		image.Rect(int(bannerLeft), int(bannerTop), int(bannerRight), int(bannerBottom)),
	); n == 0 {
		t.Error("the banner is empty")
	}
}

// TestMarkIcons checks that a maverick draws the mark icon when the source
// has it, and the letter badge when it does not.
func TestMarkIcons(t *testing.T) {
	d := sample()
	x := colLeft + colWidth - rowRightPad
	top := rowsTop + rowPitch
	r := image.Rect(int(x-markSize), int(top+4), int(x), int(top+rowPitch-4))

	whites := func(src Source) int {
		img, err := New(NewIcons(src)).Render(t.Context(), d, OG)
		if err != nil {
			t.Fatal(err)
		}

		n := 0

		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if c := img.RGBAAt(x, y); c.R > 0xf0 && c.G > 0xf0 && c.B > 0xf0 {
					n++
				}
			}
		}

		return n
	}

	with := (&fakeSource{}).get
	without := func(ctx context.Context, path string) ([]byte, error) {
		if strings.HasPrefix(path, "mark/") {
			return nil, ErrNoIcon
		}

		return with(ctx, path)
	}

	if n := whites(without); n == 0 {
		t.Error("no letter in the badge without a mark icon")
	}

	if n := whites(with); n != 0 {
		t.Errorf("the mark icon drew %d white pixels, as a badge", n)
	}
}

func extras() []Card {
	return []Card{
		{
			Number: "001",
			Title:  "Fate of the Nonbelievers",
			Rarity: "Special",
			Type:   "reference",
			Group:  "prophecy",
		},
		{
			Number: "002",
			Title:  "Expect the Unexpected",
			Rarity: "Special",
			Type:   "reference",
			Group:  "prophecy",
		},
		{
			Number: "003",
			Title:  "Forge Ahead with Confidence",
			Rarity: "Special",
			Type:   "reference",
			Group:  "prophecy",
		},
		{
			Number: "004",
			Title:  "Overreach",
			Rarity: "Special",
			Type:   "reference",
			Group:  "prophecy",
		},
		{
			Number: "500",
			Title:  "Bloodless Coup of the Many Names",
			Rarity: "Special",
			Type:   "reference",
			Group:  "archonpower",
		},
	}
}

// TestExtras checks the cards outside the houses: the 12 rows still have
// ink, and the line under the rule has ink in the cell of each card (the
// token creature and the extras).
func TestExtras(t *testing.T) {
	d := sample()
	d.Extras = extras()
	img := render(t, d, OG)

	pitch := (rowsBottom - rowsTop) / 12

	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	// The line under the rule moves down by the shift.
	shift := (&painter{k: 1, fonts: fs, icons: iconSet{}, deck: d}).bottomShift()

	for col := range 3 {
		x := colLeft + float64(col)*colStep

		for row := range 12 {
			top := rowsTop + float64(row)*pitch
			if inkIn(img, image.Rect(int(x), int(top), int(x+colWidth), int(top+pitch))) == 0 {
				t.Errorf("column %d row %d has no ink", col, row)
			}
		}
	}

	// The 6 cards and "Enhanced" share one line.
	n := len(d.items()) + 1
	cell := (barRight - barLeft) / float64(n)
	mid := itemsMid + shift

	for i := range n {
		x := barLeft + float64(i)*cell
		if inkIn(img, image.Rect(int(x), int(mid)-12, int(x+cell), int(mid)+12)) == 0 {
			t.Errorf("cell %d under the rule has no ink", i)
		}
	}
}

// TestIconVersion checks that the image version changes with the icon set.
func TestIconVersion(t *testing.T) {
	data := map[string]string{"rarity/rare.svg": "a"}
	src := func(_ context.Context, path string) ([]byte, error) {
		if v, ok := data[path]; ok {
			return []byte(v), nil
		}

		return nil, ErrNoIcon
	}

	paths := IconPaths([]string{"mars"}, []string{"worldscollide"})
	if !slices.Contains(paths, "mark/maverick.svg") || !slices.Contains(paths, "house/mars.webp") {
		t.Errorf("IconPaths: %v", paths)
	}

	d := sample()
	icons := NewIcons(src)
	r := New(icons)

	if r.Version(d) != d.Version() || icons.Version() != "" {
		t.Error("a version before a Warm")
	}

	if err := icons.Warm(t.Context(), paths); err != nil {
		t.Fatal(err)
	}

	v1 := r.Version(d)

	icons2 := NewIcons(func(ctx context.Context, path string) ([]byte, error) {
		if path == "rarity/rare.svg" {
			return []byte("b"), nil
		}

		return src(ctx, path)
	})
	if err := icons2.Warm(t.Context(), paths); err != nil {
		t.Fatal(err)
	}

	if v1 == d.Version() || New(icons2).Version(d) == v1 {
		t.Error("the version did not change with the icons")
	}
}

// TestNameSpans checks the split of a name into fonts.
func TestNameSpans(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	if s, ok := fs.nameSpans("Lt. Lastbud"); !ok || len(s) != 1 || s[0].font != fs.heading {
		t.Errorf("a Latin name: %v %v", s, ok)
	}

	if _, ok := fs.nameSpans("Lt. 婭"); ok {
		t.Error("a name with a letter that no font has")
	}

	// Inter as a fallback font draws the letters it has in its own span.
	fs.fallback = []*opentype.Font{fs.text}
	if s, ok := fs.nameSpans("Ab Ω"); !ok || len(s) != 1 {
		t.Errorf("Inter Bold has Greek: %v %v", s, ok)
	}

	spans, w := fs.fitSpans(
		[]span{{font: fs.heading, scale: 1, text: strings.Repeat("Long ", 30)}},
		40,
		22,
		300,
	)
	if w > 300 || !strings.HasSuffix(spans[len(spans)-1].text, "…") {
		t.Errorf("a long name is not cut: %d %q", w, spans[0].text)
	}
}

// TestPacketsAndSet checks that the bar shows the packets between the token
// and "Enhanced" on the bottom line, and that the set label is at the left
// under the banner.
func TestPacketsAndSet(t *testing.T) {
	// The packets are in the middle of the image, also with cards under the
	// rule and "Enhanced".
	mid := image.Rect(600-60, int(barBottom)-30, 600+60, int(barBottom)+6)
	label := image.Rect(int(colLeft), int(labelBase)-18, int(colLeft)+120, int(labelBase)+4)

	d := sample()
	if n := inkIn(render(t, d, OG), mid); n != 0 {
		t.Errorf("bar middle without packets has %d ink pixels", n)
	}

	d.Packets = []Packet{{Name: "Verokter's Theorem"}, {Name: "Molluscaller"}}
	img := render(t, d, OG)

	if inkIn(img, mid) == 0 {
		t.Error("bar middle with packets has no ink")
	}

	if inkIn(img, label) == 0 {
		t.Error("the set label at the left has no ink")
	}
}

// TestTextFont checks the font of a card name: KF Card for Latin letters,
// and Inter for a letter that KF Card does not have.
func TestTextFont(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	if f, _ := fs.textFont("Æmber Imp, Kőbányai"); f != fs.card {
		t.Error("a Latin card name is not in KF Card")
	}

	if f, _ := fs.textFont("Посланник"); f != fs.text {
		t.Error("a Cyrillic card name is not in Inter")
	}
}

// TestQRFillsBox checks that the QR code takes the same share of the image
// at the link preview size and at the print size, and that the box keeps
// the same space at the top and at the right.
func TestQRFillsBox(t *testing.T) {
	share := func(size preview.Size) (float64, float64) {
		img := render(t, sample(), size)
		b := img.Bounds()
		minX, maxX, minY := b.Max.X, 0, b.Max.Y

		for y := range b.Dy() / 3 {
			for x := b.Dx() * 3 / 4; x < b.Dx(); x++ {
				if !far(img.RGBAAt(x, y), qrInk) {
					minX, maxX, minY = min(minX, x), max(maxX, x), min(minY, y)
				}
			}
		}

		w := float64(b.Dx())

		return float64(maxX-minX+1) / w, (w - float64(maxX+1)) - float64(minY)
	}

	og, ogGap := share(OG)
	pr, prGap := share(Print)

	if d := og - pr; d > 0.003 || d < -0.003 {
		t.Errorf("QR width share: OG %.4f, print %.4f", og, pr)
	}

	if og < 0.09 {
		t.Errorf("QR width share %.4f, want 0.09 or more", og)
	}

	// The code sits in the middle of the box, so the gaps at the right and
	// at the top of the code are the same.
	for _, g := range []float64{ogGap, prGap} {
		if g < -2 || g > 2 {
			t.Errorf("QR right gap minus top gap = %.0f px, want 0", g)
		}
	}
}

// TestExtrasFit checks that the token creature and the real names of the
// sample extras fit the line under the rule without a cut.
func TestExtrasFit(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	d := sample()
	d.Extras = extras()
	d.Extras[4].Title = "Bloodless Coup"
	p := &painter{k: 1, fonts: fs, icons: iconSet{}, deck: d}

	items := d.items()
	w := sum(p.itemWidths(items, itemMin)) + int(itemGap)*(len(items)-1)
	if w > int(barRight-barLeft) {
		t.Errorf(
			"extras at the smallest size are %d px wide, want at most %.0f",
			w,
			barRight-barLeft,
		)
	}
}

// TestAccoladeGrid checks that more accolades take more rows of smaller
// badges.
func TestAccoladeGrid(t *testing.T) {
	for _, c := range []struct{ n, rows, per int }{
		{1, 1, 1}, {5, 1, 5}, {20, 1, 20}, {33, 2, 17}, {40, 2, 20}, {60, 2, 30}, {100, 2, 32},
	} {
		rows, per, h := accoladeGrid(c.n, accoladeBand(0))
		if rows != c.rows || per != c.per {
			t.Errorf(
				"accoladeGrid(%d) = %d rows of %d, want %d of %d",
				c.n,
				rows,
				per,
				c.rows,
				c.per,
			)
		}

		if float64(rows)*h+float64(rows-1)*accRowGap > accoladeBand(0)+0.01 {
			t.Errorf("accoladeGrid(%d): %d rows of %.1f px are too tall", c.n, rows, h)
		}
	}
}

// TestAccoladePath checks that only a Master Vault accolade image loads.
func TestAccoladePath(t *testing.T) {
	for img, want := range map[string]bool{
		AccoladeBase + "TDVN2026.webp":     true,
		AccoladeBase:                       false,
		AccoladeBase + "../x.png":          false,
		AccoladeBase + "a.png?x=1":         false,
		"https://example.test/a.png":       false,
		"":                                 false,
		"rarity/rare.svg":                  false,
		"http://" + AccoladeBase[8:] + "a": false,
	} {
		if got := accoladePath(Accolade{Image: img}) != ""; got != want {
			t.Errorf("accoladePath(%q) = %v, want %v", img, got, want)
		}
	}
}

// TestAccolades checks the accolade area: empty without accolades, and
// badges with a name, a plain badge or "+N" with them.
func TestAccolades(t *testing.T) {
	area := image.Rect(int(accLeft), int(accTop), int(accRight), int(accTop+accoladeBand(0)))
	d := sample()

	if n := inkIn(render(t, d, OG), area); n != 0 {
		t.Errorf("the area without accolades has %d ink pixels", n)
	}

	src := &fakeSource{}
	r := New(NewIcons(src.get))

	for _, accs := range [][]Accolade{
		{{Name: "Treasure Deck Vietnam 2026", Image: AccoladeBase + "TDVN2026.webp"}},
		{{Name: "Plain", Image: "https://example.test/a.png"}},
		slices.Repeat([]Accolade{{Name: "Win", Image: AccoladeBase + "W.png"}}, 40),
	} {
		d.Accolades = accs

		img, err := r.Render(t.Context(), d, OG)
		if err != nil {
			t.Fatal(err)
		}

		if inkIn(img, area) == 0 {
			t.Errorf("%d accolades (%q): no ink in the area", len(accs), accs[0].Name)
		}
	}
}

// TestBucketSourceAccolade checks that an accolade image comes from Master
// Vault and an icon from the public bucket.
func TestBucketSourceAccolade(t *testing.T) {
	var urls []string

	client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		urls = append(urls, req.URL.String())

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("x")),
			Request:    req,
		}, nil
	})}

	src := BucketSource(client)
	for _, path := range []string{AccoladeBase + "W.png", "rarity/rare.svg"} {
		if _, err := src(t.Context(), path); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{AccoladeBase + "W.png", kfui.Icon("rarity/rare.svg")}
	if !slices.Equal(urls, want) {
		t.Errorf("urls = %q, want %q", urls, want)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// blankFrames holds the empty frame of each image size: *image.RGBA by
// image.Point{w, h}.
var blankFrames sync.Map

// blankFrame returns the frame of a w×h image without a deck: the textured
// backdrop and parchment.
func blankFrame(w, h int) *image.RGBA {
	key := image.Point{X: w, Y: h}
	if f, ok := blankFrames.Load(key); ok {
		img, _ := f.(*image.RGBA)

		return img
	}

	f, _ := blankFrames.LoadOrStore(key, frame(w, h, float64(w)/baseW))
	img, _ := f.(*image.RGBA)

	return img
}

// TestBottomShift checks that the line under the rule is at the bottom,
// and that the accolade band takes the space above the rule.
func TestBottomShift(t *testing.T) {
	d := sample()
	d.Packets = []Packet{{Name: "Molluscaller"}}
	p := &painter{k: 1, deck: d}

	want := barBottom - itemsMid - capHalf
	if got := p.bottomShift(); math.Abs(got-want) > 0.01 {
		t.Errorf("a line under the rule: shift %.1f, want %.1f", got, want)
	}

	d.Token, d.Extras, d.Packets = nil, nil, nil
	d.Houses = nil
	p.deck = d

	if d.hasBar() {
		t.Fatal("a deck without cards, packets and an enhanced card has a bar")
	}

	if got := p.bottomShift(); math.Abs(got-(barBottom-itemsMid)) > 0.01 {
		t.Errorf("no line under the rule: shift %.1f", got)
	}

	if accoladeBand(p.bottomShift()) <= accoladeBand(0) {
		t.Error("the accolade band does not grow when the rule moves down")
	}
}

// TestOneBarLine checks that the token creature, the extras, the packets
// and "Enhanced" share one line under the rule.
func TestOneBarLine(t *testing.T) {
	d := sample()
	d.Extras = extras()
	d.Packets = []Packet{{Name: "Verokter's Theorem"}, {Name: "Molluscaller"}}

	if !d.Enhanced() {
		t.Fatal("the sample deck is not enhanced")
	}

	img := render(t, d, OG)
	p := &painter{k: 1, deck: d}
	mid := itemsMid + p.bottomShift()

	// The line has ink at the left (the cards), in the middle and at the
	// right end ("Enhanced").
	for _, x := range []float64{barLeft, (barLeft + barRight) / 2, barRight - 80} {
		if inkIn(img, image.Rect(int(x), int(mid)-12, int(x)+80, int(mid)+12)) == 0 {
			t.Errorf("the line under the rule has no ink at x %.0f", x)
		}
	}

	// Under the line there is no other line.
	below := image.Rect(int(barLeft), int(mid)+14, int(barRight), int(mid)+40)
	if n := inkIn(img, below); n > 0 {
		t.Errorf("%d ink pixels under the line", n)
	}
}

// TestCapWidths checks that only the longest widths are cut.
func TestCapWidths(t *testing.T) {
	w := []int{50, 300, 100, 400}
	capWidths(w, 550)

	if want := []int{50, 200, 100, 200}; !slices.Equal(w, want) {
		t.Errorf("capWidths = %v, want %v", w, want)
	}

	w = []int{50, 60}
	capWidths(w, 200)

	if want := []int{50, 60}; !slices.Equal(w, want) {
		t.Errorf("capWidths with room = %v, want %v", w, want)
	}
}

// TestRarityPath checks the rarity icon of an anomaly, a skybeast and a
// revenant, and that an anomaly copy has no mark.
func TestRarityPath(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		card Card
		want string
	}{
		{Card{Rarity: "Rare", Anomaly: true}, "rarity/anomaly.svg"},
		{Card{Rarity: "Skybeast"}, "rarity/skybeast.svg"},
		{Card{Rarity: "Revenant"}, "rarity/revenant.svg"},
		{Card{Rarity: "Variant"}, "rarity/special.svg"},
	} {
		if got := rarityPath(c.card); got != c.want {
			t.Errorf("rarityPath(%+v) = %q, want %q", c.card, got, c.want)
		}
	}

	for _, m := range marks {
		if m.has(Card{Anomaly: true}) {
			t.Errorf("an anomaly copy has the %s mark", m.letter)
		}
	}
}

// TestProphecyPairs checks that the prophecies pair in the Master Vault
// order: the first with the second, and the third with the fourth.
func TestProphecyPairs(t *testing.T) {
	d := Deck{
		Token: &Card{Number: "110", Title: "Merchant", Rarity: "Token Creature", Type: "creature"},
		Extras: []Card{
			{
				Number: "15",
				Title:  "The Cards Will Tell",
				Rarity: "Special",
				Type:   "reference",
				Group:  "prophecy",
			},
			{
				Number: "9",
				Title:  "Look How Far You've Come",
				Rarity: "Special",
				Type:   "reference",
				Group:  "prophecy",
			},
			{
				Number: "13",
				Title:  "Stars Aligned",
				Rarity: "Special",
				Type:   "reference",
				Group:  "prophecy",
			},
			{
				Number: "7",
				Title:  "Heads, I Win",
				Rarity: "Special",
				Type:   "reference",
				Group:  "prophecy",
			},
			{
				Number: "1",
				Title:  "Archon Power",
				Rarity: "Special",
				Type:   "reference",
				Group:  "archonpower",
			},
		},
	}
	items := d.items()

	var got []bool
	for i := range items {
		got = append(got, paired(items, i))
	}

	want := []bool{false, true, false, true, false, false}
	if !slices.Equal(got, want) {
		t.Errorf("paired = %v, want %v", got, want)
	}

	if n := countPairs(items); n != 2 {
		t.Errorf("countPairs = %d, want 2", n)
	}

	// The cards under the rule show the icons of their deck page rows.
	icons := [][2]string{
		{items[0].kind, items[0].typ}, {items[1].kind, items[1].typ}, {items[5].kind, items[5].typ},
	}
	wantIcons := [][2]string{
		{"type/tokencreature.svg", "type/creature.svg"},
		{"", "type/prophecy.svg"},
		{"", "type/archonpower.svg"},
	}

	if !slices.Equal(icons, wantIcons) {
		t.Errorf("icons = %v, want %v", icons, wantIcons)
	}

	render(t, d, OG)
}

func TestBlank(t *testing.T) {
	img := Blank(Tile)
	if b := img.Bounds(); b.Dx() != Tile.W || b.Dy() != Tile.H {
		t.Fatalf("Blank is %v, want %dx%d", b, Tile.W, Tile.H)
	}
}

// TestUniqueVersion checks that the unique mark changes the image version
// only of a deck with a unique copy.
func TestUniqueVersion(t *testing.T) {
	d := sample()
	before := d.Version()
	if !strings.Contains(string(mustJSON(t, d)), `"Legacy"`) ||
		strings.Contains(string(mustJSON(t, d)), `"Unique"`) {
		t.Error("a deck without a unique copy writes the unique field")
	}
	d.Houses[0].Cards[0].Unique = true
	if d.Version() == before {
		t.Error("a unique copy keeps the image version")
	}
}

func mustJSON(t *testing.T, d Deck) []byte {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
