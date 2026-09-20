// Package billing is the Polar integration: two hosted sessions and one
// webhook, over raw HTTP. Polar is the merchant of record, so it is the
// seller; we send the customer to its pages and listen for what happened.
// See spec/10-polar.md.
package billing

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL  string
	HTTP     *http.Client
	token    string
	secret   string            // webhook signing secret, whsec_...
	products map[string]string // plan key -> Polar product id
}

// New builds a client. baseURL is Polar's API, or the sandbox's. productID
// is the Default plan's product, which is the one env var that already
// exists; SetProduct adds the others.
func New(token, webhookSecret, productID, baseURL string) *Client {
	if baseURL == "" {
		baseURL = "https://api.polar.sh"
	}
	c := &Client{
		BaseURL: strings.TrimSuffix(baseURL, "/"), HTTP: &http.Client{Timeout: 15 * time.Second},
		token: token, secret: webhookSecret, products: map[string]string{},
	}
	c.SetProduct(Default, productID)
	return c
}

// SetProduct names the Polar product a plan is sold as. An empty id leaves
// the plan unsold, which is what an unset env var means: the tier cannot be
// checked out, rather than quietly charging at another tier's product.
func (c *Client) SetProduct(plan, productID string) {
	if productID == "" {
		delete(c.products, plan)
		return
	}
	c.products[plan] = productID
}

// Sold reports whether this plan has a product behind it.
func (c *Client) Sold(plan string) bool { return c.products[plan] != "" }

// PlanFor maps a Polar product id back to a plan key, for the webhook: which
// of the two the customer actually bought. An id that is not one of ours is
// refused rather than defaulted (spec/21 §8) — see the caller, which keeps
// the plan the account had and logs the id.
//
// The annual product resolves to its plan, not to a plan of its own: paying
// for Company a year at a time is still Company, and the limits are the
// plan's. It is mapped here even though nothing sells it yet, because the
// failure without it is the expensive one — an annual customer's product id
// unrecognised, so their plan never moves off the default.
func (c *Client) PlanFor(productID string) (string, bool) {
	for plan, id := range c.products {
		if id == productID && productID != "" {
			return strings.TrimSuffix(plan, yearly), true
		}
	}
	return "", false
}

// Configured reports whether checkout can be offered at all.
func (c *Client) Configured() bool { return c.token != "" && len(c.products) > 0 }

type CheckoutParams struct {
	UserID     int64
	Email      string
	Plan       string // the tier the customer picked; see CheckoutURL
	SuccessURL string
	ReturnURL  string
}

// CheckoutURL creates a checkout session. Our user id rides on the customer
// as external_customer_id, so every later event names the account directly.
func (c *Client) CheckoutURL(ctx context.Context, p CheckoutParams) (string, error) {
	// No plan, or a plan with no product configured, is an error and never a
	// fallback to whichever product happens to be set. Falling back is
	// exactly the bug this replaces: the customer who clicked "Start at $79"
	// was sent to the $129 product because there was only ever one id here.
	// A refusal is a support email; a wrong charge is a refund and a lie.
	productID, ok := c.products[p.Plan]
	if !ok {
		return "", fmt.Errorf("no product configured for plan %q", p.Plan)
	}
	body := map[string]any{
		"products":             []string{productID},
		"success_url":          p.SuccessURL,
		"return_url":           p.ReturnURL,
		"external_customer_id": strconv.FormatInt(p.UserID, 10),
		"customer_email":       p.Email,
	}
	return c.post(ctx, "/v1/checkouts/", body, "url")
}

// PortalURL creates a customer portal session, where the customer changes
// the card or cancels; the outcome comes back through the webhook.
func (c *Client) PortalURL(ctx context.Context, userID int64, returnURL string) (string, error) {
	body := map[string]any{"external_customer_id": strconv.FormatInt(userID, 10), "return_url": returnURL}
	return c.post(ctx, "/v1/customer-sessions/", body, "customer_portal_url")
}

func (c *Client) post(ctx context.Context, path string, body map[string]any, field string) (string, error) {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("polar: %w", err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		// Polar's own message is safe to surface; the token is never in it.
		return "", fmt.Errorf("polar: status %d: %s", res.StatusCode, polarMessage(out))
	}
	var m map[string]any
	if json.Unmarshal(out, &m) != nil {
		return "", errors.New("polar: malformed response")
	}
	url, _ := m[field].(string)
	if url == "" {
		return "", fmt.Errorf("polar: no %s in response", field)
	}
	return url, nil
}

// polarMessage pulls the human-readable part out of an error body: a
// "detail" string, a list of validation errors, or an OAuth-style pair.
func polarMessage(raw []byte) string {
	var e struct {
		Detail           json.RawMessage `json:"detail"`
		Error            string          `json:"error"`
		ErrorDescription string          `json:"error_description"`
	}
	if json.Unmarshal(raw, &e) == nil {
		var s string
		if json.Unmarshal(e.Detail, &s) == nil && s != "" {
			return s
		}
		var list []struct {
			Msg string `json:"msg"`
		}
		if json.Unmarshal(e.Detail, &list) == nil && len(list) > 0 {
			var msgs []string
			for _, x := range list {
				msgs = append(msgs, x.Msg)
			}
			return strings.Join(msgs, "; ")
		}
		if e.ErrorDescription != "" {
			return e.ErrorDescription
		}
		if e.Error != "" {
			return e.Error
		}
	}
	if len(raw) > 200 {
		raw = raw[:200]
	}
	return string(raw)
}

// tolerance is how old a webhook timestamp may be. Outside it a captured
// event could be replayed indefinitely.
const tolerance = 5 * time.Minute

// keys returns the HMAC keys a secret may stand for. Standard Webhooks uses
// the base64 after "whsec_"; secrets Polar issued before 2026-09-08 signed
// with the bytes of the whole string. Both are accepted, as Polar's SDKs do.
func keys(secret string) [][]byte {
	out := [][]byte{[]byte(secret)}
	if raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_")); err == nil && len(raw) > 0 {
		out = append([][]byte{raw}, out...)
	}
	return out
}

func mac(key []byte, id, ts string, body []byte) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(id))
	h.Write([]byte("."))
	h.Write([]byte(ts))
	h.Write([]byte("."))
	h.Write(body)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// Sign produces a webhook-signature value the way Polar does today, from
// the id and timestamp that travel in their own headers. Tests use it; the
// legacy scheme is SignLegacy.
func Sign(secret, id string, at time.Time, body []byte) string {
	return "v1," + mac(keys(secret)[0], id, strconv.FormatInt(at.Unix(), 10), body)
}

// SignLegacy signs with the bytes of the whole secret string, the scheme of
// secrets issued before 2026-09-08.
func SignLegacy(secret, id string, at time.Time, body []byte) string {
	return "v1," + mac([]byte(secret), id, strconv.FormatInt(at.Unix(), 10), body)
}

// VerifySignature checks the three Standard Webhooks headers against the raw
// body, in constant time, within the timestamp tolerance. The header may
// carry several space-separated signatures during a secret rotation.
func (c *Client) VerifySignature(body []byte, id, ts, header string, now time.Time) error {
	if id == "" || ts == "" || header == "" {
		return errors.New("polar: missing signature headers")
	}
	if c.secret == "" { // an empty key is still a key: HMAC("", ...) verifies fine
		return errors.New("polar: no webhook secret configured")
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return errors.New("polar: malformed signature timestamp")
	}
	if d := now.Sub(time.Unix(sec, 0)); d > tolerance || d < -tolerance {
		return errors.New("polar: signature timestamp outside tolerance")
	}
	var want [][]byte
	for _, k := range keys(c.secret) {
		want = append(want, []byte(mac(k, id, ts, body)))
	}
	for _, part := range strings.Fields(header) {
		v, sig, ok := strings.Cut(part, ",")
		if !ok || v != "v1" {
			continue
		}
		for _, w := range want {
			if hmac.Equal([]byte(sig), w) {
				return nil
			}
		}
	}
	return errors.New("polar: signature mismatch")
}

type Subscription struct {
	ID, CustomerID, Status string
	PeriodEnd              time.Time
	CancelAtPeriodEnd      bool
	UserID                 int64 // from customer.external_id; zero if absent
	// Email is the address Polar has for the customer. It is carried for one
	// purpose: naming the human in the log line when the event matches no
	// account. It is never matched on — see the webhook handler for why.
	Email string
	// ModifiedAt is the subscription object's own last-modified stamp, which
	// is what orders two events about the same subscription. Zero when Polar
	// sent none, which means this event cannot be ordered at all.
	ModifiedAt time.Time
	// ProductID is which of our Polar products was bought, and so which plan
	// the customer is on. Polar sends it both at the top of the subscription
	// and inside `product`; the flat field is preferred and the nested one is
	// the fallback, because a payload carrying only one of them has been seen.
	ProductID string
}

// Event is the part of a Polar event the webhook acts on. The event id is
// not in the body: it is the webhook-id header. Types the webhook does not
// handle parse to a type only, so they can be acknowledged.
type Event struct {
	Type         string
	Subscription *Subscription
}

func ParseEvent(body []byte) (Event, error) {
	var raw struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil || raw.Type == "" {
		return Event{}, errors.New("polar: malformed event")
	}
	ev := Event{Type: raw.Type}
	if strings.HasPrefix(raw.Type, "subscription.") {
		var o struct {
			ID                string     `json:"id"`
			Status            string     `json:"status"`
			CurrentPeriodEnd  *time.Time `json:"current_period_end"`
			ModifiedAt        *time.Time `json:"modified_at"`
			CancelAtPeriodEnd bool       `json:"cancel_at_period_end"`
			CustomerID        string     `json:"customer_id"`
			ProductID         string     `json:"product_id"`
			Product           struct {
				ID string `json:"id"`
			} `json:"product"`
			Customer struct {
				ID         string `json:"id"`
				ExternalID string `json:"external_id"`
				Email      string `json:"email"`
			} `json:"customer"`
		}
		if err := json.Unmarshal(raw.Data, &o); err != nil || o.ID == "" {
			return Event{}, errors.New("polar: malformed subscription")
		}
		uid, _ := strconv.ParseInt(o.Customer.ExternalID, 10, 64)
		sub := &Subscription{ID: o.ID, CustomerID: o.CustomerID, Status: o.Status, CancelAtPeriodEnd: o.CancelAtPeriodEnd, UserID: uid, Email: o.Customer.Email, ProductID: o.ProductID}
		if sub.ProductID == "" {
			sub.ProductID = o.Product.ID
		}
		if sub.CustomerID == "" {
			sub.CustomerID = o.Customer.ID
		}
		if o.CurrentPeriodEnd != nil {
			sub.PeriodEnd = o.CurrentPeriodEnd.UTC()
		}
		if o.ModifiedAt != nil {
			sub.ModifiedAt = o.ModifiedAt.UTC()
		}
		ev.Subscription = sub
	}
	return ev, nil
}

// PlanStatus maps Polar's subscription status onto ours. Empty means there
// is nothing to apply yet: the payment is still pending.
func PlanStatus(polarStatus string) string {
	switch polarStatus {
	case "active", "trialing":
		return "active"
	case "past_due":
		return "past_due"
	case "incomplete", "incomplete_expired":
		return ""
	default:
		return "canceled"
	}
}
