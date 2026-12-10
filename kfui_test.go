package kfui_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/dmikalova/mklv-ui/lang"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/theme"

	kfui "github.com/dmikalova/keyforge-ui"
)

// TestThemesPassContrast builds every theme in both modes. A theme that
// fails a contrast pair fails here, in CI, and not at the start of a site.
func TestThemesPassContrast(t *testing.T) {
	t.Parallel()

	cfg, err := kfui.ThemeConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Mode != theme.System {
		t.Errorf("default mode %q, want system", cfg.Mode)
	}

	b, err := kfui.Themes()
	if err != nil {
		t.Fatal(err)
	}

	themes := b.Themes()
	if want := len(cfg.Themes) * 2; len(themes) != want {
		t.Fatalf("got %d themes, want %d (each theme in dark and light)", len(themes), want)
	}

	for _, th := range themes {
		if fails := theme.Check(th); len(fails) > 0 {
			t.Errorf("%s (%s): %v", th.Name, th.Mode, fails)
		}

		if b.Favicon(th.Name, th.Mode) == "" {
			t.Errorf("%s (%s) has no favicon", th.Name, th.Mode)
		}
	}
}

func TestHouseThemes(t *testing.T) {
	t.Parallel()

	cfg, err := kfui.ThemeConfig()
	if err != nil {
		t.Fatal(err)
	}

	houses := []string{
		"default", "brobnar", "dis", "ekwidon", "geistoid", "keyraken", "logos", "mars",
		"ouboros", "redemption", "sanctum", "saurian", "shadows", "skyborn",
		"star-alliance", "unfathomable", "untamed",
	}

	var got []string
	for _, s := range cfg.Themes {
		got = append(got, s.Name)

		if s.Label == "" {
			t.Errorf("theme %s has no label", s.Name)
		}
	}

	if strings.Join(got, ",") != strings.Join(houses, ",") {
		t.Errorf("themes %v, want %v", got, houses)
	}

	if cfg.Cookie.Name != kfui.ThemeCookie || cfg.Cookie.Domain != kfui.Domain {
		t.Errorf("cookie %+v", cfg.Cookie)
	}

	if !strings.Contains(kfui.Favicon(), "{{primary-container}}") {
		t.Error("the favicon template has no role placeholder")
	}
}

func TestApps(t *testing.T) {
	t.Parallel()

	names := map[string]string{
		kfui.Landing: "keyforge.cards", kfui.Learn: "Learn", kfui.Decks: "Decks",
		kfui.Gallery: "Cards", kfui.Amasser: "Amasser", kfui.KeyFordle: "KeyFordle",
		kfui.Chains: "Chains", kfui.Bingo: "Bingo",
	}

	seen := map[string]bool{}

	for _, a := range kfui.Apps {
		if seen[a.ID] {
			t.Errorf("app %s twice", a.ID)
		}

		seen[a.ID] = true

		if names[a.ID] != a.Name {
			t.Errorf("app %s is named %q, want %q", a.ID, a.Name, names[a.ID])
		}

		if a.ID != kfui.Landing && a.Group == "" {
			t.Errorf("app %s has no group", a.ID)
		}

		if !strings.HasSuffix(a.Host, kfui.Domain) || a.Description == "" || a.Repo == "" {
			t.Errorf("app %+v", a)
		}
	}

	if len(seen) != len(names) {
		t.Errorf("%d apps, want %d", len(seen), len(names))
	}

	tools := kfui.InGroup(kfui.GroupTools)
	if len(tools) != 3 || tools[0].ID != kfui.Decks || tools[1].ID != kfui.Gallery {
		t.Errorf("tools %+v", tools)
	}

	if g, _ := kfui.AppByID(kfui.Gallery); g.URL() != "https://gallery.keyforge.cards" ||
		g.SourceURL() != "https://github.com/dmikalova/keyforge-gallery" {
		t.Errorf("gallery %+v", g)
	}
}

func TestNewSite(t *testing.T) {
	t.Parallel()

	site, err := kfui.NewSite(kfui.Site{
		App:      kfui.Gallery,
		Static:   fstest.MapFS{"css/app.css": {Data: []byte("body{}")}},
		Title:    "KeyForge card gallery",
		Credits:  []layout.Credit{kfui.CreditMasterVault},
		Storage:  []layout.Entry{{Name: "kfsearch.size", Purpose: "the card size"}},
		Feedback: true,
		Styles:   []string{"css/app.css"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if site.Name != "Cards" || site.Origin != "https://gallery.keyforge.cards" ||
		site.Parent.URL != "https://keyforge.cards" || site.LogoText != "KeyForge" || site.Logo.Src != "" {
		t.Errorf("site %+v", site)
	}

	var b strings.Builder
	if err := layout.Shell(site, layout.Page{}).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()
	for _, want := range []string{
		"<title>KeyForge card gallery</title>",
		`<link rel="preconnect" href="https://storage.googleapis.com">`,
		"Search every KeyForge card",
		`<a class="mk-mark" href="https://keyforge.cards"`,
		`<span class="mk-logo-text">KeyForge</span>`,
		`<span class="mk-name">Cards</span>`,
		`data-mk-tile="untamed"`,
		"<code>kf-theme</code>", "<code>kf-theme-mode</code>",
		kfui.ServerFeedback,
		"Ghost Galaxy does not endorse this site.",
		"https://github.com/dmikalova/keyforge-gallery",
		`<a href="https://keyforge.cards/privacy">Privacy</a>`,
		`<a href="https://keyforge.cards/terms">Terms</a>`,
		// The site CSS is in the page (mklv-ui layout).
		`<style>body{}</style>`,
		`<link rel="preload" href="/static/kfui/font/TeutonFett-Regular.woff?v=`,
		`@font-face{font-family:"TeutonFett";src:url("/static/kfui/font/TeutonFett-Regular.woff?v=`,
		`--mk-font-heading:"TeutonFett",serif;--mk-font-heading-weight:400`,
		// The card fonts are in the page, with versioned URLs.
		`src: url("/static/kfui/font/Bombardier-subset.woff2?v=`,
		`src: url("/static/kfui/font/RopaSans-Regular-subset.woff2?v=`,
		`--kf-font-stat: "Bombardier"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page has no %s", want)
		}
	}

	if strings.Contains(html, "<code>tz</code>") || strings.Contains(html, "tz.js") {
		t.Error("a site without TZ lists the tz cookie or loads tz.js")
	}

	if _, err := kfui.NewSite(kfui.Site{App: "nope"}); err == nil {
		t.Error("NewSite took an unknown app")
	}
}

func TestNewSiteTZ(t *testing.T) {
	t.Parallel()

	site, err := kfui.NewSite(kfui.Site{App: kfui.KeyFordle, Static: fstest.MapFS{}, TZ: true})
	if err != nil {
		t.Fatal(err)
	}

	var b strings.Builder
	if err := layout.Shell(site, layout.Page{}).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()
	for _, want := range []string{
		"<code>tz</code>",
		`<script src="/static/mklv-ui/js/tz.js?v=`,
		`data-domain="keyforge.cards"`,
		`<span class="mk-name">KeyFordle</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page has no %s", want)
		}
	}
}

// TestNewSiteLanguages checks the language cookie in the About dialog and
// the Language dialog of a site with languages.
func TestNewSiteLanguages(t *testing.T) {
	t.Parallel()

	site, err := kfui.NewSite(kfui.Site{App: kfui.Gallery, Static: fstest.MapFS{}, Languages: true})
	if err != nil {
		t.Fatal(err)
	}

	site.Language = kfui.Language([]lang.Language{{Code: "en"}, {Code: "de"}})

	var b strings.Builder
	if err := layout.Shell(site, layout.Page{Lang: "de"}).
		Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()
	for _, want := range []string{
		"<code>kf-lang</code>",
		`<html lang="de"`,
		`data-mk-cookie="kf-lang" data-mk-param="lang" data-mk-default="en" data-mk-domain="keyforge.cards"`,
		`Deutsch</`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page has no %s", want)
		}
	}
}

func TestServices(t *testing.T) {
	t.Parallel()

	a, ok := kfui.AppByID(kfui.Login)
	if !ok || a.Host != "login.keyforge.cards" || a.Group != "" {
		t.Fatalf("login %+v %v", a, ok)
	}

	for _, app := range kfui.Apps {
		if app.ID == kfui.Login {
			t.Fatal("login is in Apps: the landing page would show it")
		}
	}

	login, err := kfui.NewSite(kfui.Site{App: kfui.Login, Static: fstest.MapFS{}})
	if err != nil || login.Account != nil {
		t.Fatalf("login: %v, account %+v", err, login.Account)
	}

	cards, err := kfui.NewSite(kfui.Site{App: kfui.Gallery, Static: fstest.MapFS{}})
	if err != nil || cards.Account == nil || cards.Account.Me != kfui.LoginURL+"/api/me" {
		t.Fatalf("gallery: %v, account %+v", err, cards.Account)
	}
}
