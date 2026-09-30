package billing

import "testing"

// The table is the product's price list. These assertions are spec/19 §4.1's
// row for row, so a change to a price or a cap has to be a deliberate edit to
// both, and cannot be a typo.
func TestThePlanTableIsSpec19Section41(t *testing.T) {
	want := map[string]Plan{
		// Indie is per domain and monthly only; Company has the annual price;
		// Starter is neither, which is the author's table of 2026-09-20.
		"indie":   {Key: "indie", Name: "Indie", Price: "$29 a month", Queries: 10, Competitors: 3, Rewrites: 3, Outreach: 5, PerDomain: true},
		"starter": {Key: "starter", Name: "Starter", Price: "$79 a month", Queries: 25, Competitors: 3, Rewrites: 5, Outreach: 10},
		"company": {Key: "company", Name: "Company", Price: "$129 a month", Queries: 50, Competitors: 5, Rewrites: 10, Outreach: 25, YearPrice: "$1,290 a year"},
	}
	if len(Plans) != len(want) {
		t.Fatalf("three plans, got %d", len(Plans))
	}
	for _, got := range Plans {
		if got != want[got.Key] {
			t.Fatalf("%s: %+v, want %+v", got.Key, got, want[got.Key])
		}
	}
	// Cheapest first: Limits falls back to Plans[0] and the fallback must be
	// the smallest allowance, not whichever row was typed first.
	for i := 1; i < len(Plans); i++ {
		if Plans[i].Queries < Plans[i-1].Queries {
			t.Fatalf("Plans must stay ordered cheapest first: %s before %s", Plans[i-1].Key, Plans[i].Key)
		}
	}
	if _, ok := PlanByKey(Default); !ok {
		t.Fatalf("Default %q is not in the table", Default)
	}
}

// The live landing links "Start at $79" to /signup?plan=starter and "Start at
// $129" to /signup?plan=full. Those links exist in the world, so both words
// have to resolve; anything else is refused rather than defaulted, because a
// default here is a customer charged a price they did not pick.
//
// "starter" resolves to the $79 plan, not to Indie. It is a key in the table
// now, so the exact match takes it, and the tier it reaches is the one that
// link's own button promised. This assertion is the difference between
// keeping that promise and charging the wrong tier.
func TestPlanKeyResolvesTheLandingsOwnLinksAndRefusesTheRest(t *testing.T) {
	for in, want := range map[string]string{
		"indie": "indie", "company": "company",
		"starter": "starter", "full": "company",
	} {
		if got, ok := PlanKey(in); !ok || got != want {
			t.Fatalf("PlanKey(%q) = %q %v, want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "enterprise", "Indie", "INDIE", "free", "pro", " indie"} {
		if got, ok := PlanKey(in); ok {
			t.Fatalf("PlanKey(%q) must refuse, got %q", in, got)
		}
	}
}

func TestLimitsAreThePlansAndAnUnknownPlanGetsTheSmallest(t *testing.T) {
	for _, p := range Plans {
		if got := LimitsFor(p.Key, "active"); got != p {
			t.Fatalf("LimitsFor(%s) = %+v, want %+v", p.Key, got, p)
		}
	}
	// Not the default plan's: a column that somehow holds something we do not
	// recognise must not buy the biggest allowance we sell. Capping a paying
	// customer is visible in a day; over-serving one is invisible for months.
	for _, junk := range []string{"", "full", "enterprise", "COMPANY"} {
		if got := LimitsFor(junk, "active"); got != Plans[0] {
			t.Fatalf("LimitsFor(%q) = %+v, want the smallest plan's", junk, got)
		}
	}
}

// spec/36 §2: users.plan is company before any purchase, so an account that
// has never paid would otherwise save Company's lists and then have to cut
// them down on buying Indie. A lapsed account keeps what it bought.
func TestAnAccountThatNeverPaidGetsTheEntryCaps(t *testing.T) {
	for _, key := range []string{"indie", "starter", "company"} {
		if got := LimitsFor(key, "none"); got != Plans[0] {
			t.Fatalf("LimitsFor(%s, none) = %s, want %s", key, got.Key, Plans[0].Key)
		}
	}
	for _, status := range []string{"active", "past_due", "canceled"} {
		if got := LimitsFor("company", status); got.Key != "company" {
			t.Fatalf("LimitsFor(company, %s) = %s, want company", status, got.Key)
		}
	}
}

// The bug this file exists for: one product id was posted to Polar whatever
// the customer picked, so "Start at $79" was charged $129.
func TestCheckoutPostsThePickedPlansProductAndNothingElse(t *testing.T) {
	srv, last, _ := fakePolar(t, `{"id":"chk","url":"https://polar.example/c","status":"open"}`, 201)
	c := New("tok", secret, "prod_company", srv.URL)
	c.SetProduct("indie", "prod_indie")

	for plan, want := range map[string]string{"indie": "prod_indie", "company": "prod_company"} {
		if _, err := c.CheckoutURL(t.Context(), CheckoutParams{UserID: 1, Plan: plan}); err != nil {
			t.Fatalf("checkout %s: %v", plan, err)
		}
		products, _ := (*last)["products"].([]any)
		if len(products) != 1 || products[0] != want {
			t.Fatalf("plan %q must post %s, got %v", plan, want, products)
		}
	}
	// No plan, and a plan with no product, are errors — never a fallback to
	// whichever product happens to be configured.
	for _, plan := range []string{"", "company_year", "enterprise"} {
		if _, err := c.CheckoutURL(t.Context(), CheckoutParams{UserID: 1, Plan: plan}); err == nil {
			t.Fatalf("plan %q must not check out", plan)
		}
	}
	c.SetProduct("indie", "")
	if _, err := c.CheckoutURL(t.Context(), CheckoutParams{UserID: 1, Plan: "indie"}); err == nil {
		t.Fatal("a plan whose product id is unset is not on sale")
	}
	if !c.Sold("company") || c.Sold("indie") {
		t.Fatal("Sold must follow the configured products")
	}
}

// What the webhook reads to know which plan was bought.
func TestPlanForMapsOnlyTheConfiguredProducts(t *testing.T) {
	c := New("tok", secret, "prod_company", "")
	c.SetProduct("indie", "prod_indie")
	for id, want := range map[string]string{"prod_indie": "indie", "prod_company": "company"} {
		if got, ok := c.PlanFor(id); !ok || got != want {
			t.Fatalf("PlanFor(%q) = %q %v, want %q", id, got, ok, want)
		}
	}
	for _, id := range []string{"", "prod_someone_else", "indie"} {
		if got, ok := c.PlanFor(id); ok {
			t.Fatalf("PlanFor(%q) must refuse, got %q", id, got)
		}
	}
	// An unconfigured client must not answer for the empty product id, which
	// is what a webhook that omitted the field carries.
	empty := New("tok", secret, "", "")
	if _, ok := empty.PlanFor(""); ok {
		t.Fatal("an empty product id is never a plan")
	}
	if empty.Configured() {
		t.Fatal("a client with no products cannot offer checkout")
	}
}

// ParseEvent has to carry the product id through, or the webhook has nothing
// to map. Polar sends it flat and nested; both are read, flat wins.
func TestTheSubscriptionCarriesItsProduct(t *testing.T) {
	ev, err := ParseEvent([]byte(`{"type":"subscription.active","data":{"id":"s1","status":"active",
		"customer":{"external_id":"7"},"product_id":"prod_indie","product":{"id":"prod_ignored"}}}`))
	if err != nil || ev.Subscription.ProductID != "prod_indie" {
		t.Fatalf("flat product_id wins: %+v %v", ev.Subscription, err)
	}
	ev, err = ParseEvent([]byte(`{"type":"subscription.active","data":{"id":"s1","status":"active",
		"customer":{"external_id":"7"},"product":{"id":"prod_company"}}}`))
	if err != nil || ev.Subscription.ProductID != "prod_company" {
		t.Fatalf("nested product is the fallback: %+v %v", ev.Subscription, err)
	}
}

// Paying for a year is still the same plan. Nothing sells the annual product
// yet, but the webhook has to recognise it the day something does: an
// unmapped product id leaves the account on whatever plan it had, so an
// annual Company customer would sit on the default forever and nobody would
// notice, because the default happens to be Company.
func TestTheAnnualProductIsTheSamePlan(t *testing.T) {
	c := New("tok", secret, "prod_company", "")
	c.SetProduct("company/year", "prod_company_year")
	for id, want := range map[string]string{"prod_company": "company", "prod_company_year": "company"} {
		if got, ok := c.PlanFor(id); !ok || got != want {
			t.Fatalf("PlanFor(%q) = %q %v, want %q", id, got, ok, want)
		}
	}
	// And it is not a plan of its own: the limits of an annual Company are
	// Company's, never the cheapest plan's fallback.
	if LimitsFor("company/year", "active") == LimitsFor("company", "active") {
		t.Fatal("'company/year' must not be a plan key; the webhook records 'company'")
	}
	// The table says Company is sold annually and Indie is not, which is
	// what the Billing page prints.
	if p, _ := PlanByKey("company"); p.YearPrice == "" {
		t.Fatal("Company has an annual price (spec/19 §4.1)")
	}
	if p, _ := PlanByKey("indie"); p.YearPrice != "" || !p.PerDomain {
		t.Fatal("Indie is monthly and per domain (spec/19 §4.1)")
	}
}
