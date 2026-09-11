// Package match decides whether a brand is mentioned in an engine answer.
// It is deterministic so acceptance criterion 3 (95% agreement) is testable.
package match

import (
	"net/url"
	"strings"
	"unicode"
)

var legalSuffixes = []string{"inc", "llc", "ltd", "gmbh", "co", "corp", "corporation", "limited", "plc", "sa", "ag", "bv", "pty"}

type Matcher struct {
	name    string
	domain  string
	aliases [][]string // tokenized
}

func New(name, domain string, extra []string) *Matcher {
	m := &Matcher{name: name, domain: strings.TrimPrefix(strings.ToLower(domain), "www.")}
	for _, a := range Aliases(name, domain, extra) {
		m.aliases = append(m.aliases, strings.Fields(a))
	}
	return m
}

// Aliases returns normalized, deduplicated brand aliases in priority order.
func Aliases(name, domain string, extra []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = Normalize(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	add(name)
	toks := strings.Fields(Normalize(name))
	if len(toks) > 1 {
		last := toks[len(toks)-1]
		for _, suf := range legalSuffixes {
			if last == suf {
				add(strings.Join(toks[:len(toks)-1], " "))
				break
			}
		}
	}
	host := strings.TrimPrefix(strings.ToLower(domain), "www.")
	if label, _, ok := strings.Cut(host, "."); ok {
		add(label)
	}
	for _, e := range extra {
		add(e)
	}
	return out
}

// Name is the brand's display name as given to New.
func (m *Matcher) Name() string { return m.name }

// AliasTokens are the tokenized aliases, for callers that need positions
// rather than a yes or no.
func (m *Matcher) AliasTokens() [][]string { return m.aliases }

// Normalize lowercases and keeps letters and digits, one space between
// tokens: the form every comparison in this package is made in.
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Mentioned is Named or Cited: the definition of presence the score has
// always used. The two halves are separate facts and are exposed separately,
// because "recommended but not the source" and "our page cited under a
// competitor's recommendation" are different problems with different fixes.
func (m *Matcher) Mentioned(text string, citedURLs []string) bool {
	return m.Cited(citedURLs) || m.Named(text)
}

// Named reports whether any alias appears in the answer text, word-bounded,
// with one edit allowed on tokens of 6+ chars.
func (m *Matcher) Named(text string) bool {
	toks := strings.Fields(Normalize(text))
	for _, alias := range m.aliases {
		if containsSeq(toks, alias) {
			return true
		}
	}
	return false
}

// Cited reports whether any cited URL is on the brand's own host.
func (m *Matcher) Cited(citedURLs []string) bool {
	for _, u := range citedURLs {
		if m.ownHost(u) {
			return true
		}
	}
	return false
}

// Position returns the 1-based index of the brand in an ordered brand list,
// or len+1 when absent.
func (m *Matcher) Position(brands []string) int {
	for i, b := range brands {
		if m.Mentioned(b, nil) {
			return i + 1
		}
	}
	return len(brands) + 1
}

func (m *Matcher) ownHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	return h == m.domain || strings.HasSuffix(h, "."+m.domain)
}

func containsSeq(toks, alias []string) bool {
	if len(alias) == 0 || len(toks) < len(alias) {
		return false
	}
outer:
	for i := 0; i+len(alias) <= len(toks); i++ {
		for j, a := range alias {
			if !tokenEq(toks[i+j], a) {
				continue outer
			}
		}
		return true
	}
	return false
}

func tokenEq(a, b string) bool {
	if a == b {
		return true
	}
	if len(b) < 6 {
		return false
	}
	return lev1(a, b)
}

// lev1 reports whether a and b are within one edit (insert, delete, replace).
func lev1(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i, j, edits := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			i++
			j++
			continue
		}
		if edits++; edits > 1 {
			return false
		}
		if len(a) == len(b) {
			i++
		}
		j++
	}
	return edits+(len(b)-j)+(len(a)-i) <= 1
}
