package kfpreview_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/webp"

	kfui "github.com/dmikalova/keyforge-ui"
	kfpreview "github.com/dmikalova/keyforge-ui/preview"
)

// cardsDraw returns a TileDraw of the Cards look with blank cards, and the
// count of its calls.
func cardsDraw(t *testing.T) (kfpreview.TileDraw, *atomic.Int32) {
	t.Helper()

	var n atomic.Int32

	a, _ := kfui.AppByID(kfui.Gallery)

	return func(ctx context.Context, _ int) (preview.Spec, error) {
		n.Add(1)

		return kfpreview.Spec(ctx, a, kfpreview.Looks[kfui.Gallery], blank)
	}, &n
}

func get(h http.Handler, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))

	return w
}

// TestRandomTileServes checks the picture and the mask of a seed: two WebP
// images of the tile size, with CORS, kept for a year. The old paths serve
// the same images.
func TestRandomTileServes(t *testing.T) {
	t.Parallel()

	draw, _ := cardsDraw(t)
	h := kfpreview.NewRandomTile(draw, 4, nil)

	w := get(h, kfui.LiveTilePath+"?s=7")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("picture: %d %q", w.Code, w.Header().Get("Content-Type"))
	}

	if w.Header().Get("Access-Control-Allow-Origin") != "*" ||
		w.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("picture headers: %v", w.Header())
	}

	if cfg, err := webp.DecodeConfig(bytes.NewReader(w.Body.Bytes())); err != nil ||
		cfg.Width != kfui.TileSize || cfg.Height != kfui.TileSize {
		t.Errorf("picture: %v %v", cfg, err)
	}

	m := get(h, kfui.LiveMaskPath+"?s=7")
	if m.Code != http.StatusOK || m.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("mask: %d %q", m.Code, m.Header().Get("Content-Type"))
	}

	if cfg, err := webp.DecodeConfig(bytes.NewReader(m.Body.Bytes())); err != nil ||
		cfg.Width != kfui.TileSize {
		t.Errorf("mask: %v %v", cfg, err)
	}

	if u := get(h, kfui.LiveTilePath); u.Code != http.StatusOK ||
		u.Header().Get("Cache-Control") != "public, max-age=3600" {
		t.Errorf("no seed: %d %q", u.Code, u.Header().Get("Cache-Control"))
	}
}

// TestRandomTileBadSeed checks that a seed out of range or not a number
// gets a 404 without a draw.
func TestRandomTileBadSeed(t *testing.T) {
	t.Parallel()

	draw, n := cardsDraw(t)
	h := kfpreview.NewRandomTile(draw, 4, nil)

	for _, q := range []string{"?s=1000", "?s=-1", "?s=x", "?s=", "?s=1&s=2"} {
		if w := get(h, kfui.LiveTilePath+q); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", q, w.Code)
		}
	}

	if n.Load() != 0 {
		t.Errorf("%d draws, want 0", n.Load())
	}
}

// TestRandomTileDrawsOnce checks that the picture and the mask of a seed,
// asked at once and again, come from one draw, and that the cache drops
// the least recently used seed.
func TestRandomTileDrawsOnce(t *testing.T) {
	t.Parallel()

	draw, n := cardsDraw(t)
	h := kfpreview.NewRandomTile(draw, 2, nil)

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { get(h, kfui.LiveTilePath+"?s=1") })
		wg.Go(func() { get(h, kfui.LiveMaskPath+"?s=1") })
	}

	wg.Wait()

	if n.Load() != 1 {
		t.Fatalf("%d draws of one seed, want 1", n.Load())
	}

	get(h, kfui.LiveTilePath+"?s=2")
	get(h, kfui.LiveTilePath+"?s=3")
	get(h, kfui.LiveTilePath+"?s=1")

	if n.Load() != 4 {
		t.Errorf("%d draws, want 4: seed 1 drops out of a cache of 2", n.Load())
	}
}

// TestRandomTileFails checks that a failed draw answers 503 that no cache
// keeps, and that the next request draws again.
func TestRandomTileFails(t *testing.T) {
	t.Parallel()

	var n atomic.Int32

	h := kfpreview.NewRandomTile(func(context.Context, int) (preview.Spec, error) {
		n.Add(1)

		return preview.Spec{}, errors.New("no image")
	}, 4, nil)

	for range 2 {
		w := get(h, kfui.LiveTilePath+"?s=5")
		if w.Code != http.StatusServiceUnavailable ||
			w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%d %q, want 503 no-store", w.Code, w.Header().Get("Cache-Control"))
		}
	}

	if n.Load() != 2 {
		t.Errorf("%d draws, want 2", n.Load())
	}
}

// TestPictureArt checks that Picture draws an image in the art box.
func TestPictureArt(t *testing.T) {
	t.Parallel()

	a, _ := kfui.AppByID(kfui.Decks)
	img := image.NewRGBA(image.Rect(0, 0, 120, 86))

	s, err := kfpreview.Spec(context.Background(), a, kfpreview.Look{
		Draw: func([]image.Image) preview.Art { return kfpreview.Picture(img) },
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := kfpreview.TileLayer(s); err != nil {
		t.Fatal(err)
	}
}

// TestRoundPictureArt checks that RoundPicture draws the image with round
// corners: the corner pixels stay clear, and the middle of each edge is
// drawn.
func TestRoundPictureArt(t *testing.T) {
	t.Parallel()

	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}

	dst := image.NewRGBA(image.Rect(0, 0, 220, 120))
	kfpreview.RoundPicture(img)(&preview.Canvas{Dst: dst, Scale: 1}, dst.Bounds())

	// The image fills 10 to 210 by 10 to 110.
	for _, p := range []image.Point{{10, 10}, {209, 10}, {10, 109}, {209, 109}} {
		if a := dst.RGBAAt(p.X, p.Y).A; a != 0 {
			t.Errorf("corner %v: alpha %d, want 0", p, a)
		}
	}

	for _, p := range []image.Point{{110, 10}, {110, 109}, {10, 60}, {209, 60}, {110, 60}} {
		if a := dst.RGBAAt(p.X, p.Y).A; a != 0xff {
			t.Errorf("edge %v: alpha %d, want 255", p, a)
		}
	}
}

// TestTornPictureArt checks that TornPicture cuts a torn edge: the outer
// line of the image is clear in places, the middle is opaque, and the band
// inside the edge is darker than the middle.
func TestTornPictureArt(t *testing.T) {
	t.Parallel()

	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}

	dst := image.NewRGBA(image.Rect(0, 0, 220, 120))
	kfpreview.TornPicture(img)(&preview.Canvas{Dst: dst, Scale: 1}, dst.Bounds())

	// The image fills 10 to 210 by 10 to 110. The tear clears the outer row.
	clearTop := 0
	for x := 10; x < 210; x++ {
		if dst.RGBAAt(x, 10).A == 0 {
			clearTop++
		}
	}

	if clearTop == 0 {
		t.Error("the top row has no clear pixel")
	}

	mid := dst.RGBAAt(110, 60)
	if mid.A != 0xff || mid.R != 0xff {
		t.Errorf("middle: %v, want white", mid)
	}

	if edge := dst.RGBAAt(110, 18); edge.A != 0 && edge.R >= mid.R {
		t.Errorf("band inside the edge: %v, want darker than the middle", edge)
	}
}

// TestRandomTileLayers checks a RandomTile that gets the pairs from
// layers: it serves the bytes of layers, gets a seed once, and answers 503
// when layers fails.
func TestRandomTileLayers(t *testing.T) {
	t.Parallel()

	var n atomic.Int32

	h := kfpreview.NewRandomTileLayers(func(_ context.Context, seed int) ([]byte, []byte, error) {
		n.Add(1)

		if seed == 9 {
			return nil, nil, errors.New("the render service is down")
		}

		return []byte("jpg"), []byte("png"), nil
	}, 4, nil)

	if w := get(h, kfui.LiveTilePath+"?s=3"); w.Code != http.StatusOK || w.Body.String() != "jpg" {
		t.Errorf("picture: %d %q", w.Code, w.Body)
	}

	if w := get(h, kfui.LiveMaskPath+"?s=3"); w.Code != http.StatusOK || w.Body.String() != "png" ||
		w.Header().Get("Content-Type") != "image/webp" {
		t.Errorf("mask: %d %q %q", w.Code, w.Body, w.Header().Get("Content-Type"))
	}

	if w := get(h, kfui.OldLiveMaskPath+"?s=3"); w.Body.String() != "png" {
		t.Errorf("old mask path: %d %q", w.Code, w.Body)
	}

	if w := get(h, kfui.OldLiveTilePath+"?s=3"); w.Body.String() != "jpg" {
		t.Errorf("old picture path: %d %q", w.Code, w.Body)
	}

	if n.Load() != 1 {
		t.Errorf("%d calls of layers for one seed, want 1", n.Load())
	}

	if w := get(h, kfui.LiveTilePath+"?s=9"); w.Code != http.StatusServiceUnavailable ||
		w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("failed layers: %d %q", w.Code, w.Header().Get("Cache-Control"))
	}
}
