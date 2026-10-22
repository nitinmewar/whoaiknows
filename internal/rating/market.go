package rating

import (
	"strings"

	"geo/internal/engine"
)

// tldMarket is the country, and the language where it is unambiguous, that a
// country-code TLD implies. A TLD not listed infers nothing.
var tldMarket = map[string][2]string{
	"pl": {"PL", "pl"}, "de": {"DE", "de"}, "fr": {"FR", "fr"}, "it": {"IT", "it"},
	"es": {"ES", "es"}, "nl": {"NL", "nl"}, "pt": {"PT", "pt"}, "br": {"BR", "pt"},
	"se": {"SE", "sv"}, "no": {"NO", "no"}, "dk": {"DK", "da"}, "fi": {"FI", "fi"},
	"cz": {"CZ", "cs"}, "hu": {"HU", "hu"}, "ro": {"RO", "ro"}, "tr": {"TR", "tr"},
	"jp": {"JP", "ja"}, "kr": {"KR", "ko"}, "at": {"AT", "de"}, "mx": {"MX", "es"},
	"ar": {"AR", "es"}, "cl": {"CL", "es"}, "co": {"CO", "es"}, "uk": {"GB", "en"},
	"au": {"AU", "en"}, "nz": {"NZ", "en"}, "ie": {"IE", "en"},
	"ch": {"CH", ""}, "be": {"BE", ""}, "ca": {"CA", ""}, "in": {"IN", ""},
}

// langHome is the one country a language points to on its own. English has
// none: an English site with a .com domain stays unlocated.
var langHome = map[string]string{
	"pl": "PL", "de": "DE", "fr": "FR", "it": "IT", "es": "ES", "nl": "NL",
	"pt": "PT", "sv": "SE", "no": "NO", "da": "DK", "fi": "FI", "cs": "CZ",
	"hu": "HU", "ro": "RO", "tr": "TR", "ja": "JP", "ko": "KR",
}

// inferMarket reads the market from the homepage's <html lang> first, then
// the domain's ccTLD, then the language's home country (spec/14 §3).
func inferMarket(domain, htmlLang string) engine.Market {
	var m engine.Market
	tags := strings.FieldsFunc(htmlLang, func(r rune) bool { return r == '-' || r == '_' })
	if len(tags) > 0 && isLetters(tags[0]) {
		m.Language = strings.ToLower(tags[0])
		if len(tags) > 1 && isLetters(tags[1]) {
			m.Country = strings.ToUpper(tags[1])
		}
	}
	// en-US is what WordPress and most templates emit when nobody set a
	// language, so it says nothing about where the buyers are.
	if m.Language == "en" && m.Country == "US" {
		m.Country = ""
	}
	if t, ok := tldMarket[domain[strings.LastIndex(domain, ".")+1:]]; ok && m.Country == "" {
		m.Country = t[0]
		if m.Language == "" {
			m.Language = t[1]
		}
	}
	if m.Country == "" {
		m.Country = langHome[m.Language]
	}
	if m.Country == "" {
		return engine.Market{} // engines ignore a language without a country
	}
	return m
}

// isLetters is a two-letter ASCII subtag.
func isLetters(s string) bool {
	return len(s) == 2 && strings.Trim(strings.ToLower(s), "abcdefghijklmnopqrstuvwxyz") == ""
}
