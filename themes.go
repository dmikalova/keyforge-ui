// Package kfui is the KeyForge layer on mklv-ui. It holds only the
// configuration that the keyforge.cards sites share: the house themes, the
// favicon template, the KeyForge logo, the app registry, the standard
// texts, and the cookie and domain settings. The components and their
// behavior are in mklv-ui.
//
// A site makes its frame with NewSite:
//
//	site, err := kfui.NewSite(kfui.Site{App: kfui.Gallery, Static: staticFS, ...})
//
// and renders each page in layout.Shell(site, page).
package kfui

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/dmikalova/mklv-ui/theme"
)

// Domain is the parent domain of the sites. The theme cookies and the tz
// cookie are on it, so every site shares the reader's choice.
const Domain = "keyforge.cards"

// ThemeCookie is the cookie of the reader's theme. The mode is in
// ThemeCookie + "-mode".
const ThemeCookie = "kf-theme"

// themesJSON holds the house themes in the mklv-theme config format. The
// sample and preview dev commands read and write it (magefiles).
//
//go:embed theme/themes.json
var themesJSON []byte

// favicon is the MKLV key: the favicon template, and the mark in the header.
//
//go:embed theme/favicon.svg
var favicon string

// themeFile is the part of the mklv-theme config that a site uses.
type themeFile struct {
	Mode    theme.Mode    `json:"mode"`
	Modes   []theme.Mode  `json:"modes"`
	Default string        `json:"default"`
	Variant theme.Variant `json:"variant"`
	Cookie  theme.Cookie  `json:"cookie"`
	Themes  []theme.Spec  `json:"themes"`
	Emoji   struct {
		URL string `json:"url"`
	} `json:"emoji"`
}

// ThemeConfig returns the house themes: the default theme and one theme for
// each house, in dark and light. The default mode is System.
func ThemeConfig() (theme.Config, error) {
	var f themeFile

	dec := json.NewDecoder(bytes.NewReader(themesJSON))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&f); err != nil {
		return theme.Config{}, fmt.Errorf("theme/themes.json: %w", err)
	}

	return theme.Config{
		Default:  f.Default,
		Mode:     f.Mode,
		Modes:    f.Modes,
		Variant:  f.Variant,
		Cookie:   f.Cookie,
		Themes:   f.Themes,
		EmojiURL: f.Emoji.URL,
		Favicon:  favicon,
	}, nil
}

// Themes builds the house themes: the CSS, the script and a favicon for
// each theme and mode. Mount the bundle in the static tree of the site.
func Themes() (*theme.Bundle, error) {
	cfg, err := ThemeConfig()
	if err != nil {
		return nil, err
	}

	return theme.NewBundle(cfg)
}

// Favicon returns the favicon template: the MKLV key, with role
// placeholders.
func Favicon() string { return favicon }
