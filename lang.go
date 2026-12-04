package kfui

import (
	"github.com/dmikalova/mklv-ui/lang"
	"github.com/dmikalova/mklv-ui/layout"
)

// LangCookie is the cookie of the language that the reader chose. It is on
// Domain, so every site shares the choice.
const LangCookie = "kf-lang"

// CookieLang keeps the language that the reader chose.
var CookieLang = layout.Entry{
	Name:     LangCookie,
	Purpose:  "the language that you chose, for all the keyforge.cards sites",
	Lifetime: "1 year",
}

// Language returns the language setting of a KeyForge site with the
// languages, English first. A site sets it on a copy of its frame for each
// request, because the languages with data can change while it runs.
func Language(langs []lang.Language) *lang.Setting {
	return &lang.Setting{
		Languages: langs,
		Default:   "en",
		Cookie:    LangCookie,
		Domain:    Domain,
		Param:     "lang",
	}
}
