package match

import "testing"

func TestAliases(t *testing.T) {
	got := Aliases("Acme Widgets Inc.", "acmewidgets.com", []string{"Acme", "ACME Widgets"})
	want := []string{"acme widgets inc", "acme widgets", "acmewidgets", "acme"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestMentioned(t *testing.T) {
	m := New("Acme Widgets Inc.", "acmewidgets.com", nil)
	cases := []struct {
		text string
		urls []string
		want bool
	}{
		{"The best option is Acme Widgets for small teams.", nil, true},
		{"Try ACME widgets, they're solid.", nil, true},
		{"Acme Widgts is popular", nil, true},     // one edit on a 6+ char token
		{"Acme is popular", nil, false},           // first word alone is not an alias
		{"Visit acmewidgets for more", nil, true}, // domain label alias
		{"I recommend Widgetron and Gizmo.", nil, false},
		{"Something acme-widgets-like but not it", nil, true}, // punctuation stripped
		{"No brands here.", []string{"https://www.acmewidgets.com/pricing"}, true},
		{"No brands here.", []string{"https://acmewidgets.com.evil.io/x"}, false},
		{"", nil, false},
	}
	for _, c := range cases {
		if got := m.Mentioned(c.text, c.urls); got != c.want {
			t.Errorf("%q urls=%v: got %v want %v", c.text, c.urls, got, c.want)
		}
	}
}

func TestShortAliasNoFuzzy(t *testing.T) {
	m := New("Zoom", "zoom.us", nil)
	if m.Mentioned("Boom is a great tool", nil) {
		t.Fatal("short alias must not fuzzy match")
	}
	if !m.Mentioned("Zoom is a great tool", nil) {
		t.Fatal("exact short alias must match")
	}
}

func TestPosition(t *testing.T) {
	m := New("Acme Widgets", "acmewidgets.com", nil)
	brands := []string{"Widgetron", "ACME Widgets", "Gizmo"}
	if got := m.Position(brands); got != 2 {
		t.Fatalf("got %d want 2", got)
	}
	if got := m.Position([]string{"Widgetron", "Gizmo"}); got != 3 {
		t.Fatalf("absent: got %d want 3", got)
	}
}

// Being named in the answer and being cited as a source are two different
// facts. Mentioned is their union, which the score has always used; the two
// halves are exposed so "recommended but not the source" and "cited inside a
// competitor's recommendation" can each be counted.
func TestNamedAndCitedAreSeparateFacts(t *testing.T) {
	m := New("Acme Widgets Inc.", "acmewidgets.com", nil)
	cases := []struct {
		text                     string
		urls                     []string
		named, cited, mentioned bool
	}{
		// Recommended, and the engine read our page: both.
		{"Acme Widgets is the best pick.", []string{"https://acmewidgets.com/pricing"}, true, true, true},
		// Recommended without being the source.
		{"Acme Widgets is the best pick.", []string{"https://techreview.example/best"}, true, false, true},
		// Our page cited under a competitor's recommendation: cited, not named.
		{"Widgetron is the best pick.", []string{"https://www.acmewidgets.com/compare"}, false, true, true},
		// Neither.
		{"Widgetron is the best pick.", []string{"https://widgetron.example/"}, false, false, false},
		// A subdomain is still our host; a lookalike is not.
		{"", []string{"https://docs.acmewidgets.com/x"}, false, true, true},
		{"", []string{"https://notacmewidgets.com/x"}, false, false, false},
	}
	for _, c := range cases {
		if got := m.Named(c.text); got != c.named {
			t.Errorf("Named(%q) = %v, want %v", c.text, got, c.named)
		}
		if got := m.Cited(c.urls); got != c.cited {
			t.Errorf("Cited(%v) = %v, want %v", c.urls, got, c.cited)
		}
		if got := m.Mentioned(c.text, c.urls); got != c.mentioned {
			t.Errorf("Mentioned(%q, %v) = %v, want %v", c.text, c.urls, got, c.mentioned)
		}
	}
}
