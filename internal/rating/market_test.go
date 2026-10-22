package rating

import (
	"testing"

	"geo/internal/engine"
)

func TestInferMarket(t *testing.T) {
	for _, c := range []struct {
		domain, lang string
		want         engine.Market
	}{
		{"bandi.pl", "", engine.Market{Country: "PL", Language: "pl"}},
		{"bandi.pl", "pl", engine.Market{Country: "PL", Language: "pl"}},
		{"acme.com", "pl-PL", engine.Market{Country: "PL", Language: "pl"}},
		{"acme.com", "pl", engine.Market{Country: "PL", Language: "pl"}},
		{"acme.com", "en", engine.Market{}},
		{"acme.com", "", engine.Market{}},
		{"shop.co.uk", "en-GB", engine.Market{Country: "GB", Language: "en"}},
		{"shop.co.uk", "", engine.Market{Country: "GB", Language: "en"}},
		{"x.ch", "", engine.Market{Country: "CH"}},
		{"x.ch", "de-CH", engine.Market{Country: "CH", Language: "de"}},
		{"x.ch", "fr", engine.Market{Country: "CH", Language: "fr"}},
		{"x.in", "", engine.Market{Country: "IN"}},
		{"acme.com", "zz", engine.Market{}},
		{"acme.com", "PL", engine.Market{Country: "PL", Language: "pl"}},
		{"acme.com", "pl_PL", engine.Market{Country: "PL", Language: "pl"}},
		{"acme.com", "en-US", engine.Market{}}, // the template default says nothing
		{"shop.co.uk", "en-US", engine.Market{Country: "GB", Language: "en"}},
		{"bandi.pl", "en", engine.Market{Country: "PL", Language: "en"}},
		{"acme.com", "eng", engine.Market{}},
	} {
		if got := inferMarket(c.domain, c.lang); got != c.want {
			t.Errorf("inferMarket(%q, %q) = %+v, want %+v", c.domain, c.lang, got, c.want)
		}
	}
}
