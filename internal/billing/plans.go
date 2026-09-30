package billing

// The plan table. Three tiers, and every number a customer is charged or
// capped by is in this one literal, so a price or a limit changes here and
// nowhere else.
//
// The table is spec/19 §4.1 as amended 2026-09-20, which spec/21 §8 points at
// for exactly this: Indie $29 with 10 questions and 3 competitors, Starter
// $79 with 25 and 3, Company $129 with 50 and 5.
//
// §4.1 was decided 2026-09-14 as "Two plans, four times apart" and deleted a
// $79 Starter by name — "that segment is out" — and PR #112 took that tier
// off the landing on that authority the same morning. The author reversed it
// the same day: three paid plans, Starter the one the page highlights. The
// amendment in §4.1 is dated and keeps the reasoning it replaces visible,
// because the last time this table and that section disagreed the page sold a
// price the checkout would not charge.
//
// Before this there was one product id in one env var and CheckoutURL posted
// it whatever the customer picked, so "Start at $79" charged $129.
type Plan struct {
	Key         string // the users.plan value, and the ?plan= slug
	Name        string
	Price       string // as a button label says it
	Queries     int
	Competitors int
	// Rewrites and Outreach are how many drafts of each kind one site may ask
	// for in seven days. Each is a paid model call (spec/36 §1).
	Rewrites int
	Outreach int
	// YearPrice is the annual price, empty when the plan is only sold
	// monthly. Polar's product carries its own recurring interval, so an
	// annual Company is a second Polar PRODUCT and not a second price on
	// the same one — which is why it is a product id of its own
	// (POLAR_PRODUCT_ID_COMPANY_YEAR) rather than a field on the checkout
	// call. The checkout is not wired for it yet; what is wired is the part
	// that would be a bug without it, PlanFor mapping that product back to
	// this plan, so an annual customer is recorded as Company and not as an
	// unknown product. spec/21 §9.
	YearPrice string
	// PerDomain is whether the price is per tracked domain rather than per
	// account (spec/19 §4.1: "Indie is per domain"). One site per account is
	// still enforced by the unique constraint and the 409 — this says what
	// the second one would cost, so the "Add a site" surface can read the
	// decision instead of re-deriving it.
	PerDomain bool
}

// yearly is the suffix on the product-map key for a plan's annual product.
// It is not a plan of its own: an annual Company account is on Company.
const yearly = "/year"

// Plans is ordered cheapest first. LimitsFor reads that order when it has to
// fall back, so the fallback is the least the product owes anyone.
var Plans = []Plan{
	{Key: "indie", Name: "Indie", Price: "$29 a month", Queries: 10, Competitors: 3, Rewrites: 3, Outreach: 5, PerDomain: true},
	{Key: "starter", Name: "Starter", Price: "$79 a month", Queries: 25, Competitors: 3, Rewrites: 5, Outreach: 10},
	{Key: "company", Name: "Company", Price: "$129 a month", Queries: 50, Competitors: 5, Rewrites: 10, Outreach: 25, YearPrice: "$1,290 a year"},
}

// Default is what users.plan holds before a webhook has said otherwise, and
// what migration 012 backfills every existing row to. It is the larger plan
// on purpose: every account that has paid so far paid $129 and was given 50
// questions and 5 competitors by the db.MaxQueries/db.MaxCompetitors
// constants this replaces, so any other default downgrades a paying customer
// at deploy time. spec/21 §8 asks for the same value under its own name.
const Default = "company"

// legacySlugs are the ?plan= words the landing's CTAs have sent that are not
// keys in the table. "full" is the live page's word for the $129 plan —
// /signup?plan=full is what "Start at $129" points at — and it is in links
// already out in the world, so it resolves rather than 422s.
//
// "starter" is deliberately no longer here. It used to map to Indie: the live
// page sold a $79 "Starter" the table did not have, and the small plan was
// the nearest honest guess at a tier that did not exist. One now does, keyed
// "starter", at $79 with the 25 questions and 3 rivals that page promised, so
// PlanKey's exact match resolves it and the person who clicked "Start at $79"
// reaches the $79 plan — which is what the link said. Keeping the alias would
// sell them Indie's 10 questions under a link that promised 25.
var legacySlugs = map[string]string{"full": "company"}

// PlanKey resolves what arrived — from a ?plan= link, a form, an old
// bookmark — to a key in the table. Exact match first, so the table always
// wins over an alias. Unknown returns false and is refused by the caller;
// nothing here falls back to a plan, because falling back to a plan is how a
// customer gets charged a price they did not pick.
func PlanKey(s string) (string, bool) {
	if _, ok := PlanByKey(s); ok {
		return s, true
	}
	if k, ok := legacySlugs[s]; ok {
		return k, true
	}
	return "", false
}

func PlanByKey(key string) (Plan, bool) {
	for _, p := range Plans {
		if p.Key == key {
			return p, true
		}
	}
	return Plan{}, false
}

// LimitsFor is what an account may spend: its plan's row, whose Name is the
// plan a refusal names. Every cap in the API and the worker reads it and
// nothing reads the table's numbers another way.
//
// An account that has never paid (status "none") gets the cheapest plan's
// caps whatever users.plan says. That column defaults to Company before any
// purchase, so without this an unpaid account saved 50 questions, bought
// Indie, and had to delete 40 before the editor took a save (spec/36 §2). A
// lapsed account keeps what it bought: it can still edit, it just cannot run.
//
// An unrecognised plan string also gets the cheapest plan's limits rather
// than the default plan's. That is the conservative direction on purpose: the
// column can only hold something unrecognised through an operator edit or a
// key renamed without a migration, and of the two ways to be wrong, capping a
// paying customer's list is visible to them and to support within a day,
// while handing a $29 customer the $129 allowance is invisible for as long as
// they keep paying.
func LimitsFor(plan, status string) Plan {
	p, ok := PlanByKey(plan)
	if !ok || status == "none" {
		return Plans[0]
	}
	return p
}
