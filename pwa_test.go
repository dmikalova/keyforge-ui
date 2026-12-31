package kfui

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/pwa"
	"github.com/dmikalova/mklv-ui/theme"
)

func TestPWAManifest(t *testing.T) {
	t.Parallel()

	m, err := PWAManifest()
	if err != nil {
		t.Fatal(err)
	}

	if m.ID != "/" || m.StartURL != "/" || m.Scope != "/" || m.Name != LogoText {
		t.Errorf("manifest = %+v", m)
	}

	shortcuts := map[string]string{}
	for _, s := range m.Shortcuts {
		shortcuts[s.Name] = s.URL
	}

	origins := map[string]bool{}
	for _, e := range m.ScopeExtensions {
		origins[e.Origin] = true
	}

	for _, a := range Apps {
		if a.ID == Landing {
			continue
		}

		if shortcuts[a.Name] != "/"+a.ID {
			t.Errorf("shortcut %s = %q", a.Name, shortcuts[a.Name])
		}

		if a.IsSite() && !origins[a.Origin()] {
			t.Errorf("scope_extensions lacks %s", a.Origin())
		}
	}

	if shortcuts["Codex"] == "" {
		t.Error("Codex has no shortcut")
	}

	if !origins[mustApp(t, Login).Origin()] {
		t.Error("scope_extensions lacks the sign-in service")
	}

	if len(shortcuts) != len(Apps)-1 {
		t.Errorf("%d shortcuts for %d apps", len(shortcuts), len(Apps)-1)
	}
}

func TestMountPWA(t *testing.T) {
	t.Parallel()

	landing := http.NewServeMux()
	if err := MountPWA(landing, Landing); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/manifest.webmanifest", "/pwa/icon-192.png", "/pwa/icon-512.png", "/pwa/icon-512-maskable.png"} {
		w := httptest.NewRecorder()
		landing.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		if w.Code != http.StatusOK {
			t.Errorf("%s: status %d", path, w.Code)
		}
	}

	w := httptest.NewRecorder()
	landing.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/pwa/icon-512-maskable.png", nil))

	img, err := png.Decode(bytes.NewReader(w.Body.Bytes()))
	if err != nil || img.Bounds().Dx() != 512 {
		t.Fatalf("maskable icon: %v %v", img, err)
	}

	// The corner is the background color, not transparent.
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0xffff {
		t.Error("maskable icon corner is transparent")
	}

	gallery := http.NewServeMux()
	if err := MountPWA(gallery, Gallery); err != nil {
		t.Fatal(err)
	}

	w = httptest.NewRecorder()
	gallery.ServeHTTP(w, httptest.NewRequest(http.MethodGet, pwa.AssociationPath, nil))

	var got map[string]map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	if got["https://keyforge.cards/"]["scope"] != "/" {
		t.Errorf("association = %v", got)
	}

	w = httptest.NewRecorder()
	gallery.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("a site other than the landing page serves a manifest: %d", w.Code)
	}

	if err := MountPWA(http.NewServeMux(), "nope"); err == nil {
		t.Error("MountPWA accepts an unknown app")
	}
}

func mustApp(t *testing.T, id string) App {
	t.Helper()

	a, ok := AppByID(id)
	if !ok {
		t.Fatalf("no app %q", id)
	}

	return a
}

// TestPWAIconDrawsTheKey checks that the key has the stroke width of the
// favicon at the size of the icon, and that the corners are round. A thin
// outline was once drawn here, because the rasterizer does not scale a
// stroke width.
func TestPWAIconDrawsTheKey(t *testing.T) {
	t.Parallel()

	b, err := pwaIconPNG(512, false)
	if err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}

	// The shaft of the key runs along the diagonal. Its stroke is 2.74 of
	// 32 units wide: 44 pixels. A point 8 pixels off the center line is in
	// it, and the background is further away.
	center := img.At(310, 310)
	if near := img.At(310+8, 310-8); near != center {
		t.Errorf("the stroke is thin: %v beside %v", near, center)
	}

	if bg := img.At(310+60, 310-60); bg == center {
		t.Error("the background has the color of the stroke")
	}

	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Error("the corner of the icon is not transparent")
	}

	m, err := pwaIconPNG(512, true)
	if err != nil {
		t.Fatal(err)
	}

	mi, err := png.Decode(bytes.NewReader(m))
	if err != nil {
		t.Fatal(err)
	}

	// The maskable mark is smaller, so the same point is background.
	if mi.At(40, 40) != mi.At(0, 0) {
		t.Error("the maskable icon has ink in its safe zone")
	}
}

func TestPWAShortcutOrderAndIcons(t *testing.T) {
	t.Parallel()

	m, err := PWAManifest()
	if err != nil {
		t.Fatal(err)
	}

	var order []string
	for _, s := range m.Shortcuts {
		order = append(order, s.URL)
	}

	if len(order) < 4 || order[0] != "/decks" || order[1] != "/gallery" || order[2] != "/codex" {
		t.Errorf("shortcuts = %v, want decks, gallery, codex first", order)
	}

	landing := http.NewServeMux()
	if err := MountPWA(landing, Landing); err != nil {
		t.Fatal(err)
	}

	seen := map[string]bool{}

	for _, s := range m.Shortcuts {
		if len(s.Icons) != 1 || seen[s.Icons[0].Src] {
			t.Fatalf("shortcut %s has no icon of its own: %+v", s.Name, s.Icons)
		}

		seen[s.Icons[0].Src] = true

		w := httptest.NewRecorder()
		landing.ServeHTTP(w, httptest.NewRequest(http.MethodGet, s.Icons[0].Src, nil))

		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" ||
			!strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("%s: %d %v", s.Icons[0].Src, w.Code, w.Header())
		}

		if _, err := png.Decode(bytes.NewReader(w.Body.Bytes())); err != nil {
			t.Errorf("%s: %v", s.Icons[0].Src, err)
		}
	}

	for _, i := range m.Icons {
		if !regexp.MustCompile(`^/pwa/icon-\d+(-maskable)?\.[0-9a-f]{10}\.png$`).
			MatchString(i.Src) {
			t.Errorf("icon %q has no content hash", i.Src)
		}
	}
}

func TestPWAManifestFollowsTheTheme(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	if err := MountPWA(mux, Landing); err != nil {
		t.Fatal(err)
	}

	colorOf := func(cookies map[string]string, hint string) string {
		r := httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil)
		for k, v := range cookies {
			r.AddCookie(&http.Cookie{Name: k, Value: v})
		}

		if hint != "" {
			r.Header.Set("Sec-CH-Prefers-Color-Scheme", hint)
		}

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)

		var m struct {
			ThemeColor string `json:"theme_color"`
			Background string `json:"background_color"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}

		if m.ThemeColor != m.Background {
			t.Errorf("theme_color %s != background_color %s", m.ThemeColor, m.Background)
		}

		return m.ThemeColor
	}

	b, err := Themes()
	if err != nil {
		t.Fatal(err)
	}

	surface := func(name string, mode theme.Mode) string {
		for _, th := range b.Themes() {
			if th.Name == name && th.Mode == mode {
				return th.Colors[theme.Surface]
			}
		}

		t.Fatalf("no theme %s %s", name, mode)

		return ""
	}

	def := b.Config().Default
	var other string

	for _, th := range b.Themes() {
		if th.Name != def {
			other = th.Name

			break
		}
	}

	light, dark := surface(def, theme.Light), surface(def, theme.Dark)
	if light == dark {
		t.Fatal("the light and the dark surface are the same")
	}

	if got := colorOf(nil, ""); got != dark {
		t.Errorf("no cookie: %s, want the dark default %s", got, dark)
	}

	if got := colorOf(map[string]string{"kf-theme-mode": "light"}, ""); got != light {
		t.Errorf("light mode: %s, want %s", got, light)
	}

	if got := colorOf(map[string]string{"kf-theme-mode": "system"}, "light"); got != light {
		t.Errorf("system mode with the light hint: %s, want %s", got, light)
	}

	if got := colorOf(
		map[string]string{"kf-theme": other, "kf-theme-mode": "dark"},
		"",
	); got != surface(
		other,
		theme.Dark,
	) {
		t.Errorf("theme %s: %s, want %s", other, got, surface(other, theme.Dark))
	}
}
