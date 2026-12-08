package decklist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/draw"

	kfui "github.com/dmikalova/keyforge-ui"
)

// IconBase is the folder of the shared icons in the public bucket.
const IconBase = kfui.PublicBucket + "images/icons/"

// maxIcon is the largest icon file that BucketSource reads.
const maxIcon = 1 << 20

// ErrNoIcon tells that the source has no such icon. The image leaves the
// icon out.
var ErrNoIcon = errors.New("decklist: no such icon")

// Source gets the bytes of an icon by its path under images/icons/, such as
// "rarity/rare.svg". It returns ErrNoIcon for an icon that does not exist.
type Source func(ctx context.Context, path string) ([]byte, error)

// BucketSource returns a Source that gets the icons from the public bucket,
// and an accolade image, a path under AccoladeBase, from Master Vault.
func BucketSource(client *http.Client) Source {
	return func(ctx context.Context, path string) ([]byte, error) {
		url := IconBase + path
		if strings.HasPrefix(path, AccoladeBase) {
			url = path
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		defer func() { _ = resp.Body.Close() }()

		switch resp.StatusCode {
		case http.StatusOK:
		case http.StatusNotFound, http.StatusForbidden:
			return nil, fmt.Errorf("%w: %s", ErrNoIcon, path)
		default:
			return nil, fmt.Errorf("decklist: get %s: %s", path, resp.Status)
		}

		return io.ReadAll(io.LimitReader(resp.Body, maxIcon))
	}
}

// Icons gets the icons from a Source once, and keeps them and their drawn
// sizes in the process. It is safe for concurrent use.
type Icons struct {
	src Source

	mu    sync.Mutex
	files map[string]*iconFile
	drawn map[drawKey]image.Image
	// version is the hash of the icons of the last Warm.
	version string
}

type iconFile struct {
	done chan struct{}
	b    []byte
	err  error
}

type drawKey struct {
	path string
	px   int
}

// NewIcons returns an icon cache over src.
func NewIcons(src Source) *Icons {
	return &Icons{src: src, files: map[string]*iconFile{}, drawn: map[drawKey]image.Image{}}
}

// file returns the bytes of an icon. Concurrent calls for one path share one
// get. A missing icon stays in the cache as missing. Another error does not
// stay, so the next call tries again.
func (ic *Icons) file(ctx context.Context, path string) ([]byte, error) {
	ic.mu.Lock()

	f, ok := ic.files[path]
	if !ok {
		f = &iconFile{done: make(chan struct{})}
		ic.files[path] = f
		ic.mu.Unlock()

		f.b, f.err = ic.src(ctx, path)
		if f.err != nil && !errors.Is(f.err, ErrNoIcon) {
			ic.mu.Lock()
			delete(ic.files, path)
			ic.mu.Unlock()
		}

		close(f.done)

		return f.b, f.err
	}

	ic.mu.Unlock()

	select {
	case <-f.done:
		return f.b, f.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// icon returns the icon at path drawn to fit a px square: an *image.Alpha
// mask for an SVG, which the caller fills with a color, or an *image.RGBA
// for a raster icon. It returns ErrNoIcon for a missing icon.
func (ic *Icons) icon(ctx context.Context, path string, px int) (image.Image, error) {
	k := drawKey{path, px}

	ic.mu.Lock()
	img, ok := ic.drawn[k]
	ic.mu.Unlock()

	if ok {
		return img, nil
	}

	b, err := ic.file(ctx, path)
	if err != nil {
		return nil, err
	}

	if strings.HasSuffix(path, ".svg") {
		img, err = svgMask(b, px)
	} else {
		img, err = rasterIcon(b, px)
	}

	if err != nil {
		return nil, fmt.Errorf("decklist: icon %s: %w", path, err)
	}

	ic.mu.Lock()
	ic.drawn[k] = img
	ic.mu.Unlock()

	return img, nil
}

// svgMask draws a single-color SVG icon into an alpha mask of a px square.
// The icon keeps its aspect and sits in the middle.
func svgMask(b []byte, px int) (*image.Alpha, error) {
	// The icons draw in currentColor, which oksvg does not know. Black
	// gives the full alpha.
	b = bytes.ReplaceAll(b, []byte("currentColor"), []byte("#000000"))
	b = splitArcs(b)

	icon, err := oksvg.ReadIconStream(bytes.NewReader(b), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, err
	}

	vw, vh := icon.ViewBox.W, icon.ViewBox.H
	if vw <= 0 || vh <= 0 {
		vw, vh = 1, 1
	}

	s := float64(px) / max(vw, vh)
	w, h := vw*s, vh*s
	icon.SetTarget((float64(px)-w)/2, (float64(px)-h)/2, w, h)

	rgba := image.NewRGBA(image.Rect(0, 0, px, px))
	scanner := rasterx.NewScannerGV(px, px, rgba, rgba.Bounds())
	icon.Draw(rasterx.NewDasher(px, px, scanner), 1)

	mask := image.NewAlpha(rgba.Bounds())
	for i := range len(mask.Pix) {
		mask.Pix[i] = rgba.Pix[i*4+3]
	}

	return mask, nil
}

// rasterIcon scales a WebP, PNG or JPEG icon to fit a px square.
func rasterIcon(b []byte, px int) (*image.RGBA, error) {
	src, err := preview.Decode(b)
	if err != nil {
		return nil, err
	}

	sb := src.Bounds()
	s := float64(px) / float64(max(sb.Dx(), sb.Dy()))
	w, h := int(float64(sb.Dx())*s+0.5), int(float64(sb.Dy())*s+0.5)

	dst := image.NewRGBA(image.Rect(0, 0, px, px))
	r := image.Rect((px-w)/2, (px-h)/2, (px-w)/2+w, (px-h)/2+h)
	draw.CatmullRom.Scale(dst, r, src, sb, draw.Over, nil)

	return dst, nil
}

// drawIcon draws an icon with its top left at x, y. A mask takes the color
// c. A nil icon draws nothing.
func drawIcon(dst *image.RGBA, img image.Image, x, y int, c color.RGBA) {
	if img == nil {
		return
	}

	r := img.Bounds().Sub(img.Bounds().Min).Add(image.Pt(x, y))

	if mask, ok := img.(*image.Alpha); ok {
		draw.DrawMask(
			dst,
			r,
			image.NewUniform(c),
			image.Point{},
			mask,
			mask.Bounds().Min,
			draw.Over,
		)

		return
	}

	draw.Draw(dst, r, img, img.Bounds().Min, draw.Over)
}

// IconPaths returns the paths of every icon that an image can show: the
// fixed rarity, type, bonus and mark icons, and the icons of the house and
// set slugs. Warm them, so Version covers them.
func IconPaths(houses, sets []string) []string {
	out := []string{}

	for _, r := range []string{
		"common", "uncommon", "rare", "special", "anomaly", "eviltwin", "skybeast", "revenant",
	} {
		out = append(out, "rarity/"+r+".svg")
	}

	for _, t := range []string{
		"creature", "action", "artifact", "upgrade", "tokencreature",
		"prophecy", "archonpower", "tide",
	} {
		out = append(out, "type/"+t+".svg")
	}

	for _, b := range []string{"aember", "capture", "damage", "draw", "discard", "power"} {
		out = append(out, "bonus/"+b+".webp")
	}

	for _, m := range marks {
		if m.icon != "" {
			out = append(out, m.icon)
		}
	}

	for _, h := range houses {
		out = append(out, housePath(h))
		out = append(out, headPath(h))
	}

	for _, s := range sets {
		out = append(out, setPath(s))
	}

	return out
}

// Warm gets the icons at paths into the cache, and sets the version of the
// icon set to a hash of their bytes. A missing icon counts as missing. It
// returns the first error other than a missing icon, and then keeps the
// version it had.
func (ic *Icons) Warm(ctx context.Context, paths []string) error {
	sorted := slices.Clone(paths)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	files := make([][]byte, len(sorted))
	errs := make([]error, len(sorted))

	var wg sync.WaitGroup

	for i, p := range sorted {
		wg.Go(func() { files[i], errs[i] = ic.file(ctx, p) })
	}

	wg.Wait()

	h := sha256.New()

	for i, p := range sorted {
		switch {
		case errors.Is(errs[i], ErrNoIcon):
			_, _ = fmt.Fprintf(h, "%s missing\n", p)
		case errs[i] != nil:
			return errs[i]
		default:
			_, _ = fmt.Fprintf(h, "%s %d %x\n", p, len(files[i]), sha256.Sum256(files[i]))
		}
	}

	ic.mu.Lock()
	ic.version = hex.EncodeToString(h.Sum(nil)[:5])
	ic.mu.Unlock()

	return nil
}

// Version returns the version of the icon set from the last Warm, or "" if
// no Warm finished.
func (ic *Icons) Version() string {
	ic.mu.Lock()
	defer ic.mu.Unlock()

	return ic.version
}
