package billing

// The plan table. Two tiers, and every number a customer is charged or
// capped by is in this one literal, so a price or a limit changes here and
// nowhere else.
//
// The table is spec/19 §4.1, "Two plans, four times apart", decided
// 2026-09-14, which spec/21 §8 points at for exactly this: Indie $29 with 10
// questions and 3 competitors, Company $129 with 50 and 5.
//
// The landing that is live disagrees. It sells a $79 "Starter" with 25
// questions and 3 rivals, which is the draft §4.1 replaced — §1 puts that
// tier's segment (local businesses) out of scope and sends indie hackers to
// the $29 plan instead. The landing is not edited here, deliberately: which
// of the two is current is a pricing decision for the author, not a decision
// for whoever happened to touch the code next. What this file guarantees is
// that the decision is an edit to the literal below either way.
//
// Before this there was one product id in one env var and CheckoutURL posted
// it whatever the customer picked, so "Start at $79" charged $129.
type Plan struct {
	Key         string // the users.plan value, and the ?plan= slug
	Name        string
	Price       string // as a button label says it
	Queries     int
	Competitors int
}

// Plans is ordered cheapest first. Limits reads that order when it has to
// fall back, so the fallback is the least the product owes anyone.
var Plans = []Plan{
	{Key: "indie", Name: "Indie", Price: "$29 a month", Queries: 10, Competitors: 3},
	{Key: "company", Name: "Company", Price: "$129 a month", Queries: 50, Competitors: 5},
}

// Default is what users.plan holds before a webhook has said otherwise, and
// what migration 012 backfills every existing row to. It is the larger plan
// on purpose: every account that has paid so far paid $129 and was given 50
// questions and 5 competitors by the db.MaxQueries/db.MaxCompetitors
// constants this replaces, so any other default downgrades a paying customer
// at deploy time. spec/21 §8 asks for the same value under its own name.
const Default = "company"

// legacySlugs are the ?plan= values the live landing's pricing CTAs send.
// They are the page's words for these two tiers and they are in links that
// are already out in the world — /signup?plan=starter is what "Start at $79"
// points at — so they resolve rather than 422. They resolve to the tier at
// the same position in the table, not to the tier with the same promise:
// "Starter" and Indie are both the small plan, while what each says you get
// for it is the conflict above, and the conflict is not this map's to settle.
var legacySlugs = map[string]string{"starter": "indie", "full": "company"}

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

// Limits is what a plan may spend: the caps that were db.MaxQueries = 50 and
// db.MaxCompetitors = 5 for every account alike.
//
// An unrecognised plan string gets the cheapest plan's limits rather than the
// default plan's. That is the conservative direction on purpose: the column
// can only hold something unrecognised through an operator edit or a key
// renamed without a migration, and of the two ways to be wrong, capping a
// paying customer's list is visible to them and to support within a day,
// while handing a $29 customer the $129 allowance is invisible for as long as
// they keep paying.
func Limits(plan string) (queries, competitors int) {
	p, ok := PlanByKey(plan)
	if !ok {
		p = Plans[0]
	}
	return p.Queries, p.Competitors
}
