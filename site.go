package kfui

import (
	"fmt"
	"io/fs"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/assets"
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
	Intro templ.Component
	// Credits are the credits of the site, such as CreditMasterVault.
	Credits []layout.Credit
	// Storage are the localStorage keys of the site.
	Storage []layout.Entry
	// Server is what the server of the site keeps, in addition to the
	// request logs and the feedback.
	Server []string
	// Languages tells that the site has the Language setting. The About
	// dialog then lists the language cookie. The site sets the languages
	// with Language.
	Languages bool
	// TZ tells that the site sets the tz cookie. The pages then load the tz
	// script of mklv-ui, with the cookie on Domain for every site.
	TZ bool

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

	bundle, err := Themes()
	if err != nil {
		return nil, err
	}

	desc := s.Description
	if desc == "" {
		desc = app.Description
	}

	cookies := []layout.Entry{CookieTheme, CookieThemeMode, CookieSession}
	if s.TZ {
		cookies = append(cookies, CookieTZ)
	}

	if s.Languages {
		cookies = append(cookies, CookieLang)
	}

	server := []string{ServerLogs}
	if s.Feedback {
		server = append(server, ServerFeedback)
	}

	server = append(server, s.Server...)

	// Every site but the sign-in service shows the sign-in item of the
	// header. The service shows its own.
	var account *layout.Account
	if app.ID != Login {
		account = &layout.Account{
			Me:      LoginURL + "/api/me",
			Refresh: LoginURL + "/refresh",
			SignIn:  LoginURL + "/?return=",
		}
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
		Theme:          bundle,
		Manifest:       s.Manifest,
		AppleTouchIcon: s.AppleTouchIcon,
		AppTitle:       s.AppTitle,
		Fonts:          s.Fonts,
		Preconnect:     []string{BucketOrigin},
		HeadingFont:    &heading,
		Styles:         append([]string{CardFontsCSS}, s.Styles...),
		Scripts:        s.Scripts,
		Datastar:       s.Datastar,
		TZ:             s.TZ,
		TZDomain:       tzDomain(s.TZ),
		Feedback:       s.Feedback,
		Account:        account,
		FeedbackHelp:   FeedbackHelp,
		About: layout.About{
			Intro:   s.Intro,
			Credits: s.Credits,
			Privacy: layout.Privacy{
				Cookies:   cookies,
				Storage:   s.Storage,
				Server:    server,
				Statement: NoTracking,
			},
			Disclaimer: Disclaimer,
			Source:     layout.Link{URL: app.SourceURL(), Label: "Source code"},
			Links: []layout.Link{
				{URL: landing.URL(), Label: "More KeyForge tools"},
				{URL: PrivacyURL, Label: "Privacy"},
				{URL: TermsURL, Label: "Terms"},
			},
		},
		Help:      s.Help,
		Search:    s.Search,
		Random:    s.Random,
		Shortcuts: s.Shortcuts,
	}, nil
}

// tzDomain returns the domain of the tz cookie of a site with the cookie,
// or "".
func tzDomain(on bool) string {
	if !on {
		return ""
	}

	return Domain
}
