package decklist

import (
	"strconv"
	"strings"

	kfui "github.com/dmikalova/keyforge-ui"
)

// AccoladeBase is the folder of the accolade images in the public bucket
// (keyforge-data ADR 0014). The image of an Accolade must be under it.
const AccoladeBase = kfui.PublicBucket + "images/accolades/"

// Accolade is one accolade of a deck, such as a tournament win.
type Accolade struct {
	Name string
	// Image is the URL of the accolade image under AccoladeBase. The image
	// shows a plain badge for another URL.
	Image string
}

// The accolade band: the parchment between the house columns and the rule.
// The band goes from accTop to accRule above the rule, and the rule moves
// down when the deck has fewer lines under it (bottomShift).
const (
	accLeft  = 44.0
	accRight = 1156.0
	accTop   = 624.0
	// accRule is the space between the band and the rule. With accTop it
	// keeps about 1 mm of print space above and under the badges.
	accRule = 22.0
	// accNatural is the height of a Master Vault accolade image (185 px) in
	// the print image, which is 2 times the layout: a badge is never larger,
	// so it keeps the sharpness of the image.
	accNatural = 185.0 / 2
	// accGap is the space between two badges: about 1 mm of print space.
	accGap = 16.0
	// accRowGap is the space between two rows of badges.
	accRowGap = 6.0
	// accAspect is the width over the height of a Master Vault accolade
	// image (153×185).
	accAspect = 153.0 / 185.0
	accRows   = 2
	// accMin is the smallest badge height before "+N".
	accMin = 20.0
)

// accoladePath returns the image path of a, or "" if its image is not in
// the accolade folder of the public bucket.
func accoladePath(a Accolade) string {
	rest, ok := strings.CutPrefix(a.Image, AccoladeBase)
	if !ok || rest == "" || strings.Contains(rest, "..") || strings.ContainsAny(rest, "?#") {
		return ""
	}

	return a.Image
}

// accoladeGrid returns the layout of n badges without names: the rows, the
// badges in a full row, and the badge height. It takes the rows (1 to
// accRows) that give the largest badges. If the badges are smaller than
// accMin, it uses accRows rows of accMin or larger, and the last cell shows
// "+N" for the rest.
func accoladeGrid(n int, height float64) (rows, per int, h float64) {
	w := accRight - accLeft
	fit := func(r, per int) float64 {
		byH := (height - float64(r-1)*accRowGap) / float64(r)
		byW := (w - float64(per-1)*accGap) / float64(per) / accAspect

		return min(byH, byW, accNatural)
	}

	for r := 1; r <= accRows; r++ {
		p := (n + r - 1) / r
		if s := fit(r, p); s > h {
			rows, per, h = r, p, s
		}
	}

	if h >= accMin {
		return rows, per, h
	}

	h = (height - float64(accRows-1)*accRowGap) / accRows

	return accRows, int((w + accGap) / (h*accAspect + accGap)), h
}

// accoladeBand returns the height of the accolade band when the rule is
// shift lower than barRule.
func accoladeBand(shift float64) float64 { return barRule + shift - accRule - accTop }

// accoladeHeight returns the badge height of n accolades in a band of
// height.
func accoladeHeight(n int, height float64) float64 {
	_, _, h := accoladeGrid(n, height)

	return h
}

// accolades draws the accolades of the deck in the band above the rule.
// They show as badges only, without their names.
func (p *painter) accolades() {
	n := len(p.deck.Accolades)
	if n == 0 {
		return
	}

	band := accoladeBand(p.shift)
	bottom := accTop + band

	rows, per, h := accoladeGrid(n, band)
	w := h * accAspect
	shown := min(n, rows*per)

	if n > shown {
		shown--
	}

	used := min(n, rows*per)
	rowsUsed := (used + per - 1) / per
	top := accTop + (bottom-accTop-(float64(rowsUsed)*(h+accRowGap)-accRowGap))/2

	for i := range used {
		row, col := i/per, i%per
		inRow := min(per, used-row*per)
		left := (accLeft+accRight)/2 - (float64(inRow)*(w+accGap)-accGap)/2
		x := left + float64(col)*(w+accGap)
		y := top + float64(row)*(h+accRowGap)

		if i == shown {
			p.moreAccolades(n-shown, x, y, w, h)

			break
		}

		p.badge(p.deck.Accolades[i], x, y, w, h)
	}
}

// badge draws the image of a in the cell x, y, w, h, or a plain badge if
// the image did not load.
func (p *painter) badge(a Accolade, x, y, w, h float64) {
	if img := p.icons.get(accoladePath(a), px2(h, p.k)); img != nil {
		// The image is in a square of side h, in the middle of it.
		drawIcon(p.dst, img, p.s(x+w/2-h/2), p.s(y), ink)

		return
	}

	d := min(w, h)
	cx, cy := (x+w/2)*p.k, (y+h/2)*p.k
	r := d / 2 * p.k
	fillRoundRect(p.dst, cx-r, cy-r, cx+r, cy+r, r, rule)
}

// moreAccolades draws "+N" in the cell x, y, w, h.
func (p *painter) moreAccolades(n int, x, y, w, h float64) {
	text := "+" + strconv.Itoa(n)
	ft := p.fonts.fit(p.fonts.bold, text, h*0.5*p.k, 8*p.k, p.s(w))
	tx := p.s(x+w/2) - measure(ft.face, ft.text)/2
	drawText(p.dst, ft.face, ft.text, tx, p.s(y+h/2)+capHeight(ft.face)/2, muted)
}
