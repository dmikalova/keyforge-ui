package kfui

import (
	"github.com/dmikalova/mklv-ui/gate"
	"github.com/dmikalova/mklv-ui/layout"
)

// PublicBucket is the public bucket of the shared KeyForge files: the card
// images, the icons, the art and the fonts.
const PublicBucket = "https://storage.googleapis.com/mklv-keyforge-cards-public/"

// LogoText is the text logo before the page name in the header, in the
// heading font. It is short for the domain, not "KeyForge", so that no site
// looks like an official KeyForge product.
const LogoText = "KF Cards"

// Disclaimer is the notice of the rights of Ghost Galaxy. Every site shows
// it in its About dialog.
const Disclaimer = "Unofficial fan site. KeyForge and its logos, key tokens, house " +
	"symbols, card text and card images are the property of Ghost Galaxy. " +
	"Ghost Galaxy does not endorse this site."

// The standard credits. A site adds the credits of its own data.
var (
	// CreditMasterVault names the source of the card data and images.
	CreditMasterVault = layout.Credit{
		Text: "Card data and images: Master Vault, by Ghost Galaxy",
		URL:  "https://www.keyforgegame.com",
	}
	// CreditEmoji names the emoji font.
	CreditEmoji = layout.Credit{
		Text: "Emoji: Noto Color Emoji, by Google (SIL Open Font License)",
		URL:  "https://github.com/googlefonts/noto-emoji",
	}
	// CreditDatastar names the Datastar library.
	CreditDatastar = layout.Credit{
		Text: "Datastar, by Star Federation (MIT License)",
		URL:  "https://github.com/starfederation/datastar",
	}
)

// SignedInCookie is the hint cookie of login (layout.Account.Hint): "1"
// while a sign-in lives, on the whole domain.
const SignedInCookie = "kf_signed_in"

// The cookies of the sites (project-standards ADR 0012).
var (
	// CookieTheme keeps the theme that the reader chose.
	CookieTheme = layout.Entry{
		Name:     ThemeCookie,
		Purpose:  "the theme that you chose, for all the KF Cards sites",
		Lifetime: "1 year",
	}
	// CookieSession is the sign-in of login.keyforge.cards. The login
	// service sets it for every site of the domain.
	CookieSession = layout.Entry{
		Name:     "kf_session",
		Purpose:  "your sign-in, set by login.keyforge.cards when you sign in",
		Lifetime: "up to 1 year, renewed when you visit",
	}
	// CookieSignedIn marks a live sign-in of login.keyforge.cards for the
	// account cache of the header. It holds no ID.
	CookieSignedIn = layout.Entry{
		Name:     SignedInCookie,
		Purpose:  "a mark that you are signed in, with no ID, so the header shows your avatar at once",
		Lifetime: "the same as kf_session",
	}
	// CookieThemeMode keeps the mode that the reader chose.
	CookieThemeMode = layout.Entry{
		Name:     ThemeCookie + "-mode",
		Purpose:  "dark, light or system mode, as you chose",
		Lifetime: "1 year",
	}
	// CookieTZ keeps the time zone of the reader, for a daily page.
	CookieTZ = layout.Entry{
		Name:     "tz",
		Purpose:  "your time zone, to find your local day",
		Lifetime: "1 year",
	}
	// CookieGate marks a browser that runs scripts, for a site behind the
	// gate of mklv-ui. It holds no ID.
	CookieGate = layout.Entry{
		Name:     gate.Cookie,
		Purpose:  "a mark that your browser runs scripts, with no ID, so the site can stop crawlers",
		Lifetime: "1 year",
	}
)

// Privacy statements.
const (
	// NoTracking closes each privacy section.
	NoTracking = "This site does not track you. It sets no other cookies, " +
		"and it loads no scripts, fonts or styles from other companies. " +
		"No cookie is used to count or follow you."
	// ServerLogs tells what the host keeps of each request.
	ServerLogs = "The host keeps request logs, with the IP address of each " +
		"request, for up to 30 days, to run and protect the site."
	// ServerFeedback tells where a feedback message goes.
	ServerFeedback = "A feedback message goes to the maintainer in a private " +
		"Discord channel, with the address of the page."
)

// FeedbackHelp is the text above the feedback field.
const FeedbackHelp = "Report a bug, a wrong card or an idea. The message goes " +
	"to the maintainer of the site, with the address of this page."

// The site-wide legal pages on the landing site. The About dialog of every
// site links to them.
const (
	// LoginURL is the sign-in service of all the keyforge.cards sites.
	LoginURL = "https://login." + Domain
	// AdminURL is the admin pages of all the keyforge.cards sites. The
	// sign-in service serves them.
	AdminURL = "https://admin." + Domain
	// PrivacyURL is the privacy policy of all the keyforge.cards sites.
	PrivacyURL = "https://" + Domain + "/privacy"
	// TermsURL is the terms of use of all the keyforge.cards sites.
	TermsURL = "https://" + Domain + "/terms"
)

// BucketOrigin is the origin of PublicBucket. Each page preconnects to it,
// because the card images and the icons come from it.
const BucketOrigin = "https://storage.googleapis.com"
