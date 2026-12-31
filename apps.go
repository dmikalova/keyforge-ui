package kfui

import "slices"

// Group is a group of apps on the landing page.
type Group string

// The groups, in landing page order.
const (
	GroupLearn     Group = "Learn"
	GroupTools     Group = "KeyForge Tools"
	GroupMiniGames Group = "KeyForge Mini Games"
)

// Groups lists the groups in landing page order.
var Groups = []Group{GroupLearn, GroupTools, GroupMiniGames}

// App is one site of keyforge.cards.
type App struct {
	// ID is the key of the app, such as "gallery".
	ID string
	// Name is the page name in the header, such as "Gallery".
	Name string
	// Host is the host of the site, such as "gallery.keyforge.cards".
	Host string
	// Path is the path of the app on Host, such as "/discord-bot", for an
	// app that is a page of another site and not a site of its own. It is
	// empty for a site.
	// A loop that builds routes, origins or site lists from Apps must skip
	// apps where !IsSite().
	Path string
	// Repo is the name of the source repository, such as
	// "keyforge-gallery".
	Repo string
	// Description is one line about the app, for the landing page.
	Description string
	// Group is the group of the app on the landing page. The landing page
	// itself has none.
	Group Group
}

// The app IDs.
const (
	Landing   = "landing"
	Learn     = "learn"
	Decks     = "decks"
	Gallery   = "gallery"
	Amasser   = "amasser"
	KeyFordle = "keyfordle"
	Chains    = "chains"
	Bingo     = "bingo"

	// DiscordBot is the page of the KeyForge Discord bot on the landing
	// site. It is not a site: it has a Path and no host of its own.
	DiscordBot = "discord-bot"
)

// Login is the ID of the sign-in service. It is in Services, not in Apps:
// it is not a tool, so the landing page and the previews leave it out.
const Login = "login"

// Codex is the ID of the KeyForge rules search. Its root is the public
// rules glossary, and the rulings manager of the judges is under /manage.
const Codex = "codex"

// Services are the sites that serve the other sites, such as the sign-in.
// NewSite and AppByID find them too.
var Services = []App{
	{
		ID: Login, Name: "Login", Host: "login.keyforge.cards", Repo: "login",
		Description: "Sign in to the KF Cards sites",
	},
}

// Apps are the sites, in landing page order.
//
// A loop that builds routes, origins or site lists from Apps must skip apps
// where !IsSite().
var Apps = []App{
	{
		ID: Landing, Name: LogoText, Host: "keyforge.cards", Repo: "keyforge.cards",
		Description: "KeyForge tools by David Mikalova",
	},
	{
		ID: Learn, Name: "Learn", Host: "learn.keyforge.cards", Repo: "keyforge-learn",
		Description: "Learn to play KeyForge, then search the rules as you play",
		Group:       GroupLearn,
	},
	{
		ID: Codex, Name: "Codex", Host: "codex.keyforge.cards", Repo: "keyforge-codex",
		Description: "Search the KeyForge rules, FAQ, timing chart and commentary",
		Group:       GroupLearn,
	},
	{
		ID: Decks, Name: "Decks", Host: "decks.keyforge.cards", Repo: "keyforge-decks",
		Description: "Search KeyForge decks by the cards in them",
		Group:       GroupTools,
	},
	{
		ID: Gallery, Name: "Gallery", Host: "gallery.keyforge.cards", Repo: "keyforge-gallery",
		Description: "Search every KeyForge card by house, set, and text",
		Group:       GroupTools,
	},
	{
		ID: Amasser, Name: "Amasser", Host: "amasser.keyforge.cards", Repo: "keyforge-amasser",
		Description: "Sync your decks from Master Vault to DoK, TCO and KF Cards",
		Group:       GroupTools,
	},
	{
		ID: DiscordBot, Name: "Discord Bot", Host: "keyforge.cards", Path: "/discord-bot",
		Repo:        "discord-bots",
		Description: "Look up KeyForge cards and decks in your Discord server",
		Group:       GroupTools,
	},
	{
		ID: KeyFordle, Name: "KeyFordle", Host: "keyfordle.keyforge.cards", Repo: "keyforge-wordle",
		Description: "Guess the KeyForge card of the day",
		Group:       GroupMiniGames,
	},
	{
		ID: Chains, Name: "Chains", Host: "chains.keyforge.cards", Repo: "keyforge-chains",
		Description: "Sort 16 KeyForge cards into 4 groups, daily",
		Group:       GroupMiniGames,
	},
	{
		ID: Bingo, Name: "Bingo", Host: "bingo.keyforge.cards", Repo: "keyforge-bingo",
		Description: "Weekly KeyForge bingo to play and track on your phone",
		Group:       GroupMiniGames,
	},
}

// URL returns the home page of the app: the origin and the Path.
func (a App) URL() string { return "https://" + a.Host + a.Path }

// IsSite reports whether the app is a site of its own, on its own host. An
// app with a Path is a page of another site: it has no host to match, no
// manifest scope, no CORS entry and no NewSite.
func (a App) IsSite() bool { return a.Path == "" }

// Origin returns the scheme and host of the app, without a slash and
// without the Path. For an app with a Path it is the origin of the site
// that serves it.
func (a App) Origin() string { return "https://" + a.Host }

// SourceURL returns the source repository of the app.
func (a App) SourceURL() string { return "https://github.com/dmikalova/" + a.Repo }

// AppByID returns the app with the ID.
func AppByID(id string) (App, bool) {
	for _, a := range slices.Concat(Apps, Services) {
		if a.ID == id {
			return a, true
		}
	}

	return App{}, false
}

// InGroup returns the apps of a group, in landing page order.
func InGroup(g Group) []App {
	var out []App

	for _, a := range Apps {
		if a.Group == g {
			out = append(out, a)
		}
	}

	return out
}
