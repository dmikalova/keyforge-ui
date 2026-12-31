package kfui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/icons"
	"github.com/dmikalova/mklv-ui/pwa"
	"github.com/dmikalova/mklv-ui/theme"
)

// PWAID is the manifest id of the installed app. The landing page serves the
// manifest, so the full id is the landing origin plus PWAID.
const PWAID = "/"

// PWAManifestPath is the path of the manifest on the landing page.
const PWAManifestPath = pwa.ManifestPath

// pwaIconDir is the path prefix of the app icons on the landing page.
const pwaIconDir = "/pwa/"

// maskInset is the part of a maskable icon that the mark leaves free on each
// side. A launcher may crop the outer 10% of the icon into a circle.
const maskInset = 0.1

// shortcutIcon is the side of the icon of a shortcut, in pixels.
const shortcutIcon = 192

// pwaShortcutFirst are the apps at the top of the shortcut menu. A phone
// shows only the first four or so, so the order matters. The other apps
// follow in the order of the registry.
var pwaShortcutFirst = []string{Decks, Gallery, Codex}

// pwaGlyphs is the picture in the icon of the shortcut of each app.
var pwaGlyphs = map[string]func(...icons.Option) templ.Component{
	Learn:      icons.Help,
	Codex:      icons.Document,
	Decks:      icons.Archive,
	Gallery:    icons.Search,
	Amasser:    icons.Download,
	KeyFordle:  icons.Today,
	Chains:     icons.Link,
	Bingo:      icons.Check,
	DiscordBot: icons.Feedback,
}

// PWAFullID returns the full manifest id of the app.
func PWAFullID() string {
	landing, _ := AppByID(Landing)

	return pwa.ID(landing.Origin(), PWAID)
}

// pwaAsset is one icon file. File has a hash of the content, so a phone that
// caches an icon for a day still gets the new one when the picture changes.
type pwaAsset struct {
	File string
	PNG  []byte
}

func hashed(base string, b []byte) pwaAsset {
	sum := sha256.Sum256(b)

	return pwaAsset{File: base + "." + hex.EncodeToString(sum[:5]) + ".png", PNG: b}
}

// pwaSet is the icons of the installed app.
type pwaSet struct {
	any192, any512, maskable pwaAsset
	apps                     map[string]pwaAsset
}

func (s pwaSet) all() []pwaAsset {
	out := []pwaAsset{s.any192, s.any512, s.maskable}
	for _, id := range slices.Sorted(mapKeys(s.apps)) {
		out = append(out, s.apps[id])
	}

	return out
}

func mapKeys[V any](m map[string]V) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

var (
	pwaOnce sync.Once
	pwaSets pwaSet
	pwaErr  error
)

func pwaAssets() (pwaSet, error) {
	pwaOnce.Do(func() { pwaSets, pwaErr = buildPWAAssets() })

	return pwaSets, pwaErr
}

func buildPWAAssets() (pwaSet, error) {
	s := pwaSet{apps: map[string]pwaAsset{}}

	for _, i := range []struct {
		dst      *pwaAsset
		size     int
		maskable bool
		name     string
	}{
		{&s.any192, 192, false, "icon-192"},
		{&s.any512, 512, false, "icon-512"},
		{&s.maskable, 512, true, "icon-512-maskable"},
	} {
		b, err := pwaIconPNG(i.size, i.maskable)
		if err != nil {
			return pwaSet{}, err
		}

		*i.dst = hashed(i.name, b)
	}

	for _, a := range Apps {
		if a.ID == Landing {
			continue
		}

		b, err := glyphIconPNG(a.ID)
		if err != nil {
			return pwaSet{}, err
		}

		s.apps[a.ID] = hashed("shortcut-"+a.ID, b)
	}

	return s, nil
}

// shortcutOrder returns the apps of the shortcut menu: pwaShortcutFirst,
// then the rest in the order of the registry.
func shortcutOrder() []App {
	var out []App

	for _, id := range pwaShortcutFirst {
		if a, ok := AppByID(id); ok {
			out = append(out, a)
		}
	}

	for _, a := range Apps {
		if a.ID != Landing && !slices.Contains(pwaShortcutFirst, a.ID) {
			out = append(out, a)
		}
	}

	return out
}

// PWAManifest returns the manifest of the installed app, with the colors of
// the default theme in dark mode. It has one shortcut for each app of the
// registry, with an icon of its own, and every site of the registry, the
// sign-in service too, in scope_extensions. MountPWA serves it with the
// colors of the theme of the reader.
func PWAManifest() (pwa.Manifest, error) {
	set, err := pwaAssets()
	if err != nil {
		return pwa.Manifest{}, err
	}

	dark, err := defaultDark()
	if err != nil {
		return pwa.Manifest{}, err
	}

	landing, _ := AppByID(Landing)
	surface := dark.Colors[theme.Surface]

	m := pwa.Manifest{
		ID:              PWAID,
		Name:            landing.Name,
		ShortName:       landing.Name,
		Description:     landing.Description,
		StartURL:        "/",
		Scope:           "/",
		ThemeColor:      surface,
		BackgroundColor: surface,
	}

	for _, i := range []struct {
		a        pwaAsset
		size     int
		purpose  string
		fallback bool
	}{
		{set.any192, 192, "any", false},
		{set.any512, 512, "any", false},
		{set.maskable, 512, "maskable", false},
	} {
		sz := strconv.Itoa(i.size)
		m.Icons = append(m.Icons, pwa.Icon{
			Src: pwaIconDir + i.a.File, Sizes: sz + "x" + sz, Type: "image/png", Purpose: i.purpose,
		})
	}

	sz := strconv.Itoa(shortcutIcon)

	for _, a := range shortcutOrder() {
		// A shortcut is a path on the landing page that redirects to the app:
		// a browser drops a shortcut outside the scope of the manifest.
		m.Shortcuts = append(m.Shortcuts, pwa.Shortcut{
			Name: a.Name,
			URL:  "/" + a.ID,
			Icons: []pwa.Icon{
				{Src: pwaIconDir + set.apps[a.ID].File, Sizes: sz + "x" + sz, Type: "image/png"},
			},
		})
	}

	for _, a := range Apps {
		if a.ID != Landing && a.IsSite() {
			m.Extend(a.Origin())
		}
	}

	for _, a := range Services {
		m.Extend(a.Origin())
	}

	return m, nil
}

var (
	bundleOnce sync.Once
	bundle     *theme.Bundle
	bundleErr  error
)

func pwaBundle() (*theme.Bundle, error) {
	bundleOnce.Do(func() { bundle, bundleErr = Themes() })

	return bundle, bundleErr
}

// pwaSurface returns the surface color of the theme of the reader: the
// theme cookie and the mode cookie. In the mode System it uses the color
// scheme hint of the browser (the landing page asks for it with Accept-CH),
// and dark without the hint. It falls back to the default theme.
func pwaSurface(r *http.Request) string {
	b, err := pwaBundle()
	if err != nil {
		return ""
	}

	name := b.Config().Default
	if c, err := r.Cookie(ThemeCookie); err == nil && c.Value != "" {
		name = c.Value
	}

	mode := ""
	if c, err := r.Cookie(ThemeCookie + "-mode"); err == nil {
		mode = c.Value
	}

	if mode != string(theme.Light) && mode != string(theme.Dark) {
		mode = r.Header.Get("Sec-CH-Prefers-Color-Scheme")
		if mode != string(theme.Light) {
			mode = string(theme.Dark)
		}
	}

	var fallback string

	for _, t := range b.Themes() {
		if string(t.Mode) != mode {
			continue
		}

		if t.Name == name {
			return t.Colors[theme.Surface]
		}

		if t.Name == b.Config().Default {
			fallback = t.Colors[theme.Surface]
		}
	}

	return fallback
}

// MountPWA adds the routes of the installed app to mux for the app with the
// ID. The landing page serves the manifest, with the colors of the theme of
// the reader, and the icons. Every other site serves the association file,
// which opts it into the scope of the app. It is the same call for each
// site:
//
//	if err := kfui.MountPWA(mux, kfui.Gallery); err != nil { ... }
//
// A site other than the landing page must not link a manifest. The landing
// page should send Accept-CH: Sec-CH-Prefers-Color-Scheme (PWAClientHint),
// so the manifest can follow the color scheme of a reader in the mode System.
func MountPWA(mux *http.ServeMux, appID string) error {
	app, ok := AppByID(appID)
	if !ok {
		return fmt.Errorf("kfui: no app %q", appID)
	}

	if !app.IsSite() {
		return fmt.Errorf("kfui: app %q is a page of %s, not a site", appID, app.Host)
	}

	if appID != Landing {
		mux.Handle("GET "+pwa.AssociationPath, pwa.Association(PWAFullID(), "/"))

		return nil
	}

	base, err := PWAManifest()
	if err != nil {
		return err
	}

	mux.Handle("GET "+PWAManifestPath, pwa.HandlerFunc(func(r *http.Request) pwa.Manifest {
		m := base
		if c := pwaSurface(r); c != "" {
			m.ThemeColor, m.BackgroundColor = c, c
		}

		return m
	}))

	set, err := pwaAssets()
	if err != nil {
		return err
	}

	for _, a := range set.all() {
		mux.Handle(
			"GET "+pwaIconDir+a.File,
			pngHandler(a.PNG, "public, max-age=31536000, immutable"),
		)
	}

	// The URLs of the first version, for an install that still links them.
	for _, o := range []struct {
		name string
		a    pwaAsset
	}{
		{"icon-192.png", set.any192}, {"icon-512.png", set.any512}, {"icon-512-maskable.png", set.maskable},
	} {
		mux.Handle("GET "+pwaIconDir+o.name, pngHandler(o.a.PNG, "no-cache"))
	}

	return nil
}

// PWAClientHint is the value of the Accept-CH header that the landing page
// sends, so the manifest request carries the color scheme of the browser.
const PWAClientHint = "Sec-CH-Prefers-Color-Scheme"

func pngHandler(b []byte, cache string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", cache)

		if r.Method != http.MethodHead {
			_, _ = w.Write(b)
		}
	})
}

// glyphIconPNG draws the icon of the shortcut of an app: a picture of the
// icon set of mklv-ui on the key tile, in the colors of the default theme.
func glyphIconPNG(appID string) ([]byte, error) {
	glyph, ok := pwaGlyphs[appID]
	if !ok {
		glyph = icons.Home
	}

	dark, err := defaultDark()
	if err != nil {
		return nil, err
	}

	var svg bytes.Buffer
	if err := glyph(icons.Size(24)).Render(context.Background(), &svg); err != nil {
		return nil, err
	}

	return drawGlyph(
		bytes.ReplaceAll(
			svg.Bytes(),
			[]byte("currentColor"),
			[]byte(dark.Colors[theme.OnPrimaryContainer]),
		),
		shortcutIcon,
		dark.Colors[theme.PrimaryContainer],
	)
}
