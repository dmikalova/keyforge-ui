package kfui_test

import (
	"context"
	"net/http"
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
		kfui.Landing: "KF Cards", kfui.Learn: "Learn", kfui.Codex: "Codex", kfui.Decks: "Decks",
		kfui.Gallery: "Gallery", kfui.Amasser: "Amasser", kfui.KeyFordle: "KeyFordle",
		kfui.Chains: "Chains", kfui.Bingo: "Bingo", kfui.DiscordBot: "Discord Bot",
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
	if len(tools) != 4 || tools[0].ID != kfui.Decks || tools[1].ID != kfui.Gallery {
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
		Feedback: true,
		Styles:   []string{"css/app.css"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if site.Name != "Gallery" || site.Origin != "https://gallery.keyforge.cards" ||
		site.Parent.URL != "https://keyforge.cards" || site.LogoText != "KF Cards" || site.Logo.Src != "" {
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
		`<span class="mk-logo-text">KF Cards</span>`,
		`<span class="mk-name">Gallery</span>`,
		`data-mk-tile="untamed"`,
		"Ghost Galaxy does not endorse this site.",
		"https://github.com/dmikalova/keyforge-gallery",
		`<a class="mk-about-link" href="https://keyforge.cards/privacy"`, "<span>Privacy policy</span>",
		`<a class="mk-about-link" href="https://keyforge.cards/terms"`, "<span>Terms of use</span>",
		// The site CSS is in the page (mklv-ui layout).
		`<style>body{}</style>`,
		`<link rel="preload" href="/static/kfui/font/TeutonFett-Regular.woff?v=`,
		`@font-face{font-family:"TeutonFett";src:url("/static/kfui/font/TeutonFett-Regular.woff?v=`,
		`--mk-font-heading:"TeutonFett",-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Noto Sans", sans-serif;--mk-font-heading-weight:400`,
		// The card fonts are in the page, with versioned URLs.
		`src: url("/static/kfui/font/Bombardier-subset.woff2?v=`,
		`src: url("/static/kfui/font/KFCard-Regular-subset.woff2?v=`,
		`--kf-font-stat: "Bombardier"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page has no %s", want)
		}
	}

	if strings.Contains(html, "tz.js") {
		t.Error("a site without TZ loads tz.js")
	}

	if _, err := kfui.NewSite(kfui.Site{App: "nope"}); err == nil {
		t.Error("NewSite took an unknown app")
	}
}

func TestNewSiteGate(t *testing.T) {
	t.Parallel()

	for _, on := range []bool{false, true} {
		site, err := kfui.NewSite(kfui.Site{App: kfui.Gallery, Static: fstest.MapFS{}, Gate: on})
		if err != nil {
			t.Fatal(err)
		}

		var b strings.Builder
		if err := layout.Shell(site, layout.Page{}).Render(context.Background(), &b); err != nil {
			t.Fatal(err)
		}

		html := b.String()
		if got := strings.Contains(html, `<script src="/static/mklv-ui/js/gate.js?v=`); got != on {
			t.Errorf("Gate %t: the page loads gate.js: %t", on, got)
		}

		if got := strings.Contains(html, `data-domain="keyforge.cards" defer>`); got != on {
			t.Errorf("Gate %t: the script has the domain: %t", on, got)
		}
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
		`<script src="/static/mklv-ui/js/tz.js?v=`,
		`data-domain="keyforge.cards"`,
		`<span class="mk-name">KeyFordle</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page has no %s", want)
		}
	}
}

// TestNewSiteLanguages checks the Language dialog of a site with languages.
func TestNewSiteLanguages(t *testing.T) {
	t.Parallel()

	site, err := kfui.NewSite(kfui.Site{App: kfui.Gallery, Static: fstest.MapFS{}})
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
		`<html lang="de"`,
		`data-mk-cookie="kf-lang" data-mk-default="en" data-mk-domain="keyforge.cards" data-mk-param="lang"`,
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
	if err != nil || login.Account == nil || login.Account.SignOut != kfui.LoginURL+"/api/logout" {
		t.Fatalf("login: %v, account %+v", err, login.Account)
	}

	cards, err := kfui.NewSite(kfui.Site{App: kfui.Gallery, Static: fstest.MapFS{}})
	if err != nil || cards.Account == nil || cards.Account.Me != kfui.LoginURL+"/api/me" ||
		cards.Account.Views != kfui.LoginURL+"/api/view" {
		t.Fatalf("gallery: %v, account %+v", err, cards.Account)
	}
}

func TestAppPath(t *testing.T) {
	t.Parallel()

	bot, ok := kfui.AppByID(kfui.DiscordBot)
	if !ok {
		t.Fatal("no discord-bot app")
	}

	if bot.URL() != "https://keyforge.cards/discord-bot" ||
		bot.Origin() != "https://keyforge.cards" {
		t.Errorf("bot URL %q, origin %q", bot.URL(), bot.Origin())
	}

	if bot.IsSite() || bot.Group != kfui.GroupTools || bot.Repo != "discord-bots" {
		t.Errorf("bot %+v", bot)
	}

	a := kfui.App{Host: "x.example", Path: "/p"}
	if a.URL() != "https://x.example/p" || a.Origin() != "https://x.example" {
		t.Errorf("URL %q, origin %q", a.URL(), a.Origin())
	}

	if (kfui.App{Host: "x.example"}).URL() != "https://x.example" {
		t.Error("URL of a site has a path")
	}

	// Only the landing page may share its host with an app: the bot is a
	// page of it, and every other app has a host of its own.
	hosts := map[string]string{}

	for _, a := range kfui.Apps {
		if a.IsSite() {
			if prev, dup := hosts[a.Host]; dup {
				t.Errorf("%s and %s share the host %s", prev, a.ID, a.Host)
			}

			hosts[a.Host] = a.ID
		}
	}

	if _, err := kfui.NewSite(kfui.Site{App: kfui.DiscordBot}); err == nil {
		t.Error("NewSite accepts the bot as a site")
	}

	if err := kfui.MountPWA(http.NewServeMux(), kfui.DiscordBot); err == nil {
		t.Error("MountPWA accepts the bot as a site")
	}
}
