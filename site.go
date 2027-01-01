package kfui

import (
	"fmt"
	"io/fs"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/icons"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/static"
)

// Site is what a site adds to the shared frame. NewSite fills in the rest:
// the themes, the logo, the parent link, the texts and the cookies.
type Site struct {
	// App is the ID of the app in Apps, such as Gallery.
	App string
	// Static is the static tree of the site. NewSite mounts the mklv-ui
	// assets and the theme bundle next to it.
	Static fs.FS
	// Title is the default page title, such as "KeyForge card gallery".
	Title string
	// Description is the default page description. The default is the
	// description of the app.
	Description string

	// Intro tells what the site is and how to use it, in the About dialog.
	// The privacy policy of keyforge.cards lists the cookies and the data of
	// every site, and the About dialog links to it.
	Intro templ.Component
	// Credits are the credits of the site, such as CreditMasterVault.
	Credits []layout.Credit
	// TZ tells that the site sets the tz cookie. The pages then load the tz
	// script of mklv-ui, with the cookie on Domain for every site.
	TZ bool
	// Gate tells that the site is behind the gate of mklv-ui. The pages
	// then load the gate cookie script, with the cookie on Domain for every
	// site. Give Domain to the gate.Config of the site too.
	Gate bool

	// Feedback shows the feedback form. Turn it on only if the site serves
	// the feedback handler.
	Feedback bool
	// Help is the content of the Help dialog.
	Help layout.Help
	// Search, Random and Shortcuts are the keys of the site. See
	// layout.Site.
	Search    bool
	Random    bool
	Shortcuts []layout.Shortcut

	// The head of the pages. See layout.Site.
	Manifest       string
	AppleTouchIcon string
	AppTitle       string
	Fonts          []layout.Font
	Styles         []string
	Scripts        []string
	Datastar       bool
}

// NewSite builds the house themes and returns the frame of the site. Its
// Files value serves the static files of the site, the mklv-ui assets and
// the themes:
//
//	mux.Handle("GET /static/", site.Files.Handler())
func NewSite(s Site) (*layout.Site, error) {
	app, ok := AppByID(s.App)
	if !ok {
		return nil, fmt.Errorf("kfui: no app %q", s.App)
	}

	if !app.IsSite() {
		return nil, fmt.Errorf("kfui: app %q is a page of %s, not a site", s.App, app.Host)
	}

	bundle, err := Themes()
	if err != nil {
		return nil, err
	}

	desc := s.Description
	if desc == "" {
		desc = app.Description
	}

	// Every site shows the account in the menu, the sign-in service too.
	account := &layout.Account{
		Me:      LoginURL + "/api/me",
		Refresh: LoginURL + "/refresh",
		SignIn:  LoginURL + "/?return=",
		// The page view counter of login (login ADR 0002).
		Views: LoginURL + "/api/view",
		// The menu shows it to an admin only.
		Admin:   AdminURL,
		SignOut: LoginURL + "/api/logout",
		// login sets it while a sign-in lives, so a sign-out on one site
		// clears the cached avatar on the others.
		Hint: SignedInCookie,
	}

	landing, _ := AppByID(Landing)
	heading := HeadingFont

	return &layout.Site{
		Name:        app.Name,
		Title:       s.Title,
		Description: desc,
		Origin:      app.Origin(),
		SiteName:    Domain,
		Parent:      layout.Link{URL: landing.URL(), Label: Domain},
		LogoText:    LogoText,
		Files: static.New(
			s.Static,
			static.Mount(assets.Prefix, assets.FS),
			bundle.Mount(),
			static.Mount(FontPrefix, fontFS),
			static.Mount(previewPrefix, previews),
		),
		Theme:    bundle,
		Manifest: manifestURL(s),
		Install: &layout.Install{
			URL: landing.URL() + "/", Manifest: landing.URL() + PWAManifestPath, ID: PWAFullID(),
			Root: s.App == Landing,
		},
		AppleTouchIcon: s.AppleTouchIcon,
		AppTitle:       s.AppTitle,
		Fonts:          s.Fonts,
		Preconnect:     []string{BucketOrigin},
		HeadingFont:    &heading,
		Styles:         append([]string{CardFontsCSS, PageCSS}, s.Styles...),
		Scripts:        s.Scripts,
		Datastar:       s.Datastar,
		TZ:             s.TZ,
		TZDomain:       tzDomain(s.TZ),
		Gate:           s.Gate,
		GateDomain:     tzDomain(s.Gate),
		Feedback:       s.Feedback,
		Account:        account,
		FeedbackHelp:   FeedbackHelp,
		About: layout.About{
			Intro:      s.Intro,
			Credits:    s.Credits,
			Disclaimer: Disclaimer,
			Source:     layout.Link{URL: app.SourceURL(), Label: "Source code"},
			Links: []layout.Link{
				{URL: landing.URL(), Label: "More KeyForge tools", Icon: icons.Home},
				{URL: PrivacyURL, Label: "Privacy policy", Icon: icons.Shield},
				{URL: TermsURL, Label: "Terms of use", Icon: icons.Document},
			},
		},
		Help:      s.Help,
		Search:    s.Search,
		Random:    s.Random,
		Shortcuts: s.Shortcuts,
	}, nil
}

// tzDomain returns the domain of a shared cookie, such as the tz cookie, of
// a site with the cookie, or "".
func tzDomain(on bool) string {
	if !on {
		return ""
	}

	return Domain
}

// manifestURL returns the manifest link of a site. Only the landing page
// has one: a manifest belongs to its origin, so the other sites join the app
// with the association file (MountPWA) and the Install app item.
func manifestURL(s Site) string {
	if s.App == Landing {
		return PWAManifestPath
	}

	return ""
}
