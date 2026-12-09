package kfpreview

import (
	"container/list"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/sync/semaphore"

	kfui "github.com/dmikalova/keyforge-ui"
)

const (
	// tileTimeout bounds one draw of a random tile, the image loads
	// included.
	tileTimeout = 15 * time.Second
	// tileDraws is the number of random tiles that draw at once.
	tileDraws = 2
	// cacheSeeded is the Cache-Control of a tile with a seed: the seed
	// picks the content, so the URL keeps its image.
	cacheSeeded = "public, max-age=31536000, immutable"
	// cacheUnseeded is the Cache-Control of a tile without a seed, which
	// shows seed 0.
	cacheUnseeded = "public, max-age=3600"
)

// TileDraw returns the spec of the random tile of a seed, such as the
// spec of an app with the art of a random deck. The same seed gives the
// same content while the data of the site stays the same.
type TileDraw func(ctx context.Context, seed int) (preview.Spec, error)

// TileLayers returns the picture and the mask of the random tile of a seed,
// as TileLayer gives them. A site uses it to draw the tile in another
// process, such as a render service.
type TileLayers func(ctx context.Context, seed int) (jpg, mask []byte, err error)

// RandomTile serves the random tile of an app (kfui.App.LiveTile) at
// kfui.LiveTilePath and kfui.LiveMaskPath. The seed in kfui.TileSeedParam
// picks the content. It draws the picture and the mask of a seed once
// (TileLayer), for the two requests at once too, and keeps the pairs of
// the last seeds. It draws a few tiles at a time.
type RandomTile struct {
	layers TileLayers
	log    *slog.Logger
	slots  *semaphore.Weighted

	mu    sync.Mutex
	size  int
	order *list.List
	items map[int]*list.Element
	calls map[int]*tileCall
}

// tilePair is the picture and the mask of a seed.
type tilePair struct {
	seed      int
	jpg, mask []byte
}

// tileCall is a draw in progress. done closes when the draw ends.
type tileCall struct {
	done chan struct{}
	pair tilePair
	err  error
}

// NewRandomTile returns a RandomTile that draws the tiles in this process
// and keeps the pairs of up to size seeds. A nil log means slog.Default.
func NewRandomTile(draw TileDraw, size int, log *slog.Logger) *RandomTile {
	return NewRandomTileLayers(func(ctx context.Context, seed int) ([]byte, []byte, error) {
		s, err := draw(ctx, seed)
		if err != nil {
			return nil, nil, err
		}

		return TileLayer(s)
	}, size, log)
}

// NewRandomTileLayers returns a RandomTile that gets the pairs from layers,
// such as from a render service, and keeps the pairs of up to size seeds.
// The draw slots bound the calls of layers. A nil log means slog.Default.
func NewRandomTileLayers(layers TileLayers, size int, log *slog.Logger) *RandomTile {
	if log == nil {
		log = slog.Default()
	}

	return &RandomTile{
		layers: layers,
		log:    log,
		slots:  semaphore.NewWeighted(tileDraws),
		size:   max(size, 1),
		order:  list.New(),
		items:  map[int]*list.Element{},
		calls:  map[int]*tileCall{},
	}
}

// Layer returns the picture and the mask of the tile of a seed, from the
// cache or drawn. A draw that fails is not kept.
func (t *RandomTile) Layer(ctx context.Context, seed int) (jpg, mask []byte, err error) {
	t.mu.Lock()

	if e, ok := t.items[seed]; ok {
		t.order.MoveToFront(e)
		p, _ := e.Value.(tilePair)
		t.mu.Unlock()

		return p.jpg, p.mask, nil
	}

	c, ok := t.calls[seed]
	if !ok {
		c = &tileCall{done: make(chan struct{})}
		t.calls[seed] = c

		// The draw does not stop when the first caller goes away: the
		// other request of the pair and the cache still want it.
		go t.run(context.WithoutCancel(ctx), seed, c)
	}

	t.mu.Unlock()

	select {
	case <-c.done:
		return c.pair.jpg, c.pair.mask, c.err
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
}

// run draws the tile of a seed, keeps it, and ends the call.
func (t *RandomTile) run(ctx context.Context, seed int, c *tileCall) {
	ctx, cancel := context.WithTimeout(ctx, tileTimeout)
	defer cancel()

	start := time.Now()
	c.pair, c.err = t.layer(ctx, seed)

	t.mu.Lock()
	delete(t.calls, seed)

	if c.err == nil {
		t.put(c.pair)
	}
	t.mu.Unlock()
	close(c.done)

	if c.err == nil {
		t.log.Info("drew a random tile", "seed", seed, "ms", time.Since(start).Milliseconds())
	}
}

// layer holds a draw slot and gets the tile of a seed.
func (t *RandomTile) layer(ctx context.Context, seed int) (tilePair, error) {
	if err := t.slots.Acquire(ctx, 1); err != nil {
		return tilePair{}, err
	}

	defer t.slots.Release(1)

	jpg, mask, err := t.layers(ctx, seed)
	if err != nil {
		return tilePair{}, err
	}

	return tilePair{seed: seed, jpg: jpg, mask: mask}, nil
}

// put keeps a pair and drops the least recently used past the size. The
// caller holds t.mu.
func (t *RandomTile) put(p tilePair) {
	if _, ok := t.items[p.seed]; ok {
		return
	}

	t.items[p.seed] = t.order.PushFront(p)

	for t.order.Len() > t.size {
		last := t.order.Back()
		t.order.Remove(last)
		lp, _ := last.Value.(tilePair)
		delete(t.items, lp.seed)
	}
}

// ServeHTTP serves the picture (kfui.LiveTilePath) or the mask
// (kfui.LiveMaskPath) of the seed in the query. A seed URL keeps its image
// in the caches for a year. A request without a seed gets seed 0 with a
// short cache. A seed that is not a number from 0 to kfui.TileSeeds-1 gets
// a 404. If the tile cannot be drawn, the answer is a 503 that no cache
// keeps, as the other live tiles do. The landing page is on another host
// and uses the mask in CSS, so the answer allows any origin.
func (t *RandomTile) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	seed, cc := 0, cacheUnseeded

	if v, ok := r.URL.Query()[kfui.TileSeedParam]; ok {
		n, ok := kfui.ParseTileSeed(v[0])
		if !ok || len(v) > 1 {
			http.NotFound(w, r)

			return
		}

		seed, cc = n, cacheSeeded
	}

	jpg, mask, err := t.Layer(r.Context(), seed)
	if err != nil {
		t.log.Warn("draw a random tile", "error", err, "seed", seed)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "no tile", http.StatusServiceUnavailable)

		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", cc)

	if strings.HasSuffix(r.URL.Path, ".png") {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(mask)

		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(jpg)
}
