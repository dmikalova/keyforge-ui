package kfui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"sync"

	"github.com/dmikalova/mklv-ui/pwa"
	"github.com/dmikalova/mklv-ui/theme"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// PWAID is the manifest id of the installed app. The landing page serves the
// manifest, so the full id is the landing origin plus PWAID.
const PWAID = "/"

// PWAManifestPath is the path of the manifest on the landing page.
const PWAManifestPath = pwa.ManifestPath

// pwaIconDir is the path prefix of the app icons on the landing page.
const pwaIconDir = "/pwa/"

// The icons of the installed app: the size, whether the mark has the extra
// space that a maskable icon needs, and the file name.
var pwaIcons = []struct {
	size     int
	maskable bool
}{{192, false}, {512, false}, {512, true}}

// maskInset is the part of a maskable icon that the mark leaves free on each
// side. A launcher may crop the outer 10% of the icon into a circle.
const maskInset = 0.1

// PWAFullID returns the full manifest id of the app.
func PWAFullID() string {
	landing, _ := AppByID(Landing)

	return pwa.ID(landing.Origin(), PWAID)
}

func pwaIconName(size int, maskable bool) string {
	name := "icon-" + strconv.Itoa(size)
	if maskable {
		name += "-maskable"
	}

	return name + ".png"
}

// PWAManifest returns the manifest of the installed app. It has one
// shortcut for each app of the registry, and every site of the registry,
// the sign-in service too, in scope_extensions.
//
// The colors are those of the default theme in dark mode. A browser fetches
// the manifest without cookies, so they cannot follow the theme of the
// reader. The theme-color tag of each page does.
func PWAManifest() (pwa.Manifest, error) {
	dark, err := defaultDark()
	if err != nil {
		return pwa.Manifest{}, err
	}

	landing, _ := AppByID(Landing)
	app := landing.Name
	surface := dark.Colors[theme.Surface]

	m := pwa.Manifest{
		ID:              PWAID,
		Name:            app,
		ShortName:       app,
		Description:     landing.Description,
		StartURL:        "/",
		Scope:           "/",
		ThemeColor:      surface,
		BackgroundColor: surface,
	}

	for _, i := range pwaIcons {
		purpose := "any"
		if i.maskable {
			purpose = "maskable"
		}

		sz := strconv.Itoa(i.size)
		m.Icons = append(m.Icons, pwa.Icon{
			Src: pwaIconDir + pwaIconName(i.size, i.maskable), Sizes: sz + "x" + sz,
			Type: "image/png", Purpose: purpose,
		})
	}

	for _, a := range Apps {
		if a.ID == Landing {
			continue
		}

		m.Shortcuts = append(m.Shortcuts, pwa.Shortcut{
			Name: a.Name,
			URL:  "/" + a.ID,
			Icons: []pwa.Icon{
				{Src: pwaIconDir + pwaIconName(192, false), Sizes: "192x192", Type: "image/png"},
			},
		})
		m.Extend(a.Origin())
	}

	for _, a := range Services {
		m.Extend(a.Origin())
	}

	return m, nil
}

// MountPWA adds the routes of the installed app to mux for the app with the
// ID. The landing page serves the manifest and the icons. Every other site
// serves the association file, which opts it into the scope of the app. It
// is the same call for each site:
//
//	if err := kfui.MountPWA(mux, kfui.Gallery); err != nil { ... }
//
// A site other than the landing page must not link a manifest.
func MountPWA(mux *http.ServeMux, appID string) error {
	if _, ok := AppByID(appID); !ok {
		return fmt.Errorf("kfui: no app %q", appID)
	}

	if appID != Landing {
		mux.Handle("GET "+pwa.AssociationPath, pwa.Association(PWAFullID(), "/"))

		return nil
	}

	m, err := PWAManifest()
	if err != nil {
		return err
	}

	mux.Handle("GET "+PWAManifestPath, m.Handler())

	for _, i := range pwaIcons {
		b, err := pwaIconPNG(i.size, i.maskable)
		if err != nil {
			return err
		}

		mux.Handle("GET "+pwaIconDir+pwaIconName(i.size, i.maskable), pngHandler(b))
	}

	return nil
}

func pngHandler(b []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=86400")

		if r.Method != http.MethodHead {
			_, _ = w.Write(b)
		}
	})
}

// defaultDark returns the default theme in dark mode.
func defaultDark() (theme.Theme, error) {
	b, err := Themes()
	if err != nil {
		return theme.Theme{}, err
	}

	def := b.Config().Default
	for _, t := range b.Themes() {
		if t.Name == def && t.Mode == theme.Dark {
			return t, nil
		}
	}

	return theme.Theme{}, fmt.Errorf("kfui: no dark %q theme", def)
}

var iconCache sync.Map

// pwaIconPNG draws the MKLV key in the colors of the default dark theme. A
// maskable icon has the color of the key background all around, so a
// launcher can crop it.
func pwaIconPNG(size int, maskable bool) ([]byte, error) {
	key := pwaIconName(size, maskable)
	if b, ok := iconCache.Load(key); ok {
		return b.([]byte), nil
	}

	b, err := drawIcon(size, maskable)
	if err != nil {
		return nil, err
	}

	iconCache.Store(key, b)

	return b, nil
}

func drawIcon(size int, maskable bool) ([]byte, error) {
	bundle, err := Themes()
	if err != nil {
		return nil, err
	}

	dark, err := defaultDark()
	if err != nil {
		return nil, err
	}

	f, err := bundle.FS().Open("favicon/" + dark.Name + "-" + string(theme.Dark) + ".svg")
	if err != nil {
		return nil, fmt.Errorf("kfui: favicon: %w", err)
	}

	defer func() { _ = f.Close() }()

	svg, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	box := float64(size)

	// The mark covers the whole icon, or the middle of a maskable one.
	pad := 0.0
	if maskable {
		pad = box * (maskInset + 0.05)
	}

	icon, err := oksvg.ReadIconStream(
		bytes.NewReader(scaleLengths(svg, (box-2*pad)/faviconViewBox)), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, fmt.Errorf("kfui: favicon: %w", err)
	}

	if maskable {
		bg, err := parseHex(dark.Colors[theme.PrimaryContainer])
		if err != nil {
			return nil, err
		}

		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, 0xff
		}

	}

	icon.SetTarget(pad, pad, box-2*pad, box-2*pad)

	icon.Draw(rasterx.NewDasher(size, size, rasterx.NewScannerGV(size, size, img, img.Bounds())), 1)

	if !maskable {
		roundCorners(img, faviconRadius/faviconViewBox*box)
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// parseHex reads a #rrggbb color.
func parseHex(s string) (color.RGBA, error) {
	var c color.RGBA

	if len(s) != 7 || s[0] != '#' {
		return c, fmt.Errorf("kfui: color %q is not #rrggbb", s)
	}

	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return c, fmt.Errorf("kfui: color %q: %w", s, err)
	}

	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, nil
}

// faviconViewBox is the side of the view box of the favicon template.
const faviconViewBox = 32

// lengthAttr matches the stroke width and the corner radius of the favicon.
var lengthAttr = regexp.MustCompile(`\b(stroke-width|rx|ry)="([0-9.]+)"`)

// scaleLengths multiplies the stroke widths and the corner radii of svg by k.
// oksvg scales the path coordinates to the target size but not these two, so
// at 512 pixels the key would be a thin outline with square corners.
func scaleLengths(svg []byte, k float64) []byte {
	return lengthAttr.ReplaceAllFunc(svg, func(m []byte) []byte {
		p := lengthAttr.FindSubmatch(m)

		v, err := strconv.ParseFloat(string(p[2]), 64)
		if err != nil {
			return m
		}

		return []byte(fmt.Sprintf(`%s="%.3f"`, p[1], v*k))
	})
}

// faviconRadius is the corner radius of the favicon tile, in view box units.
const faviconRadius = 7.0

// roundCorners makes the corners of img transparent outside a circle of
// radius r, with a soft edge. oksvg does not draw the rx of a rect.
func roundCorners(img *image.RGBA, r float64) {
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5

			// The distance to the corner circle, in the four corners only.
			cx, cy := px, py
			corner := 0

			switch {
			case px < r:
				cx, corner = r, corner+1
			case px > w-r:
				cx, corner = w-r, corner+1
			}

			switch {
			case py < r:
				cy, corner = r, corner+1
			case py > h-r:
				cy, corner = h-r, corner+1
			}

			// Only a pixel in a corner square has both a cx and a cy moved.
			if corner < 2 {
				continue
			}

			cover := math.Min(1, math.Max(0, r-math.Hypot(px-cx, py-cy)+0.5))
			if cover >= 1 {
				continue
			}

			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(c.R) * cover), G: uint8(float64(c.G) * cover),
				B: uint8(float64(c.B) * cover), A: uint8(float64(c.A) * cover),
			})
		}
	}
}
