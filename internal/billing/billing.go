// Package billing is the Stripe integration: two hosted sessions and one
// webhook, over raw HTTP. The SDK would add a large dependency for this.
package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
	key     string
	secret  string // webhook signing secret
	priceID string
}

func New(key, webhookSecret, priceID string) *Client {
	return &Client{
		BaseURL: "https://api.stripe.com", HTTP: &http.Client{Timeout: 15 * time.Second},
		key: key, secret: webhookSecret, priceID: priceID,
	}
}

// Configured reports whether checkout can be offered at all.
func (c *Client) Configured() bool { return c.key != "" && c.priceID != "" }

type CheckoutParams struct {
	UserID     int64
	Email      string
	CustomerID string // set for a returning customer, so Stripe does not make a second one
	SuccessURL string
	CancelURL  string
}

// CheckoutURL creates a subscription Checkout Session. The user id rides on
// the session and on the subscription's metadata, so every later event can
// be tied to the account no matter which arrives first.
func (c *Client) CheckoutURL(ctx context.Context, p CheckoutParams) (string, error) {
	uid := strconv.FormatInt(p.UserID, 10)
	form := url.Values{}
	form.Set("mode", "subscription")
	form.Set("line_items[0][price]", c.priceID)
	form.Set("line_items[0][quantity]", "1")
	form.Set("success_url", p.SuccessURL)
	form.Set("cancel_url", p.CancelURL)
	form.Set("client_reference_id", uid)
	form.Set("subscription_data[metadata][user_id]", uid)
	if p.CustomerID != "" {
		form.Set("customer", p.CustomerID)
	} else {
		form.Set("customer_email", p.Email)
	}
	return c.session(ctx, "/v1/checkout/sessions", form)
}

// PortalURL creates a Customer Portal session, where the customer changes
// the card or cancels; the outcome comes back through the webhook.
func (c *Client) PortalURL(ctx context.Context, customerID, returnURL string) (string, error) {
	form := url.Values{"customer": {customerID}, "return_url": {returnURL}}
	return c.session(ctx, "/v1/billing_portal/sessions", form)
}

func (c *Client) session(ctx context.Context, path string, form url.Values) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("stripe: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		// Stripe's own message is safe to surface; the key is never in it.
		return "", fmt.Errorf("stripe: status %d: %s", res.StatusCode, stripeMessage(raw))
	}
	var out struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(raw, &out) != nil || out.URL == "" {
		return "", errors.New("stripe: no url in response")
	}
	return out.URL, nil
}

func stripeMessage(raw []byte) string {
	var e struct {
		Error struct{ Message string } `json:"error"`
	}
	if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	if len(raw) > 200 {
		raw = raw[:200]
	}
	return string(raw)
}

// tolerance is how old a webhook timestamp may be. Outside it a captured
// event could be replayed indefinitely.
const tolerance = 5 * time.Minute

// Sign produces a Stripe-Signature header value. Stripe does this for real
// deliveries; tests use it to build valid and invalid ones.
func Sign(secret string, body []byte, at time.Time) string {
	t := strconv.FormatInt(at.Unix(), 10)
	return "t=" + t + ",v1=" + mac(secret, t, body)
}

func mac(secret, t string, body []byte) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(t))
	h.Write([]byte("."))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// VerifySignature checks the header against the raw body, in constant time,
// within the timestamp tolerance.
func (c *Client) VerifySignature(body []byte, header string, now time.Time) error {
	var ts string
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			ts = v
		case "v1":
			sigs = append(sigs, v)
		}
	}
	if ts == "" || len(sigs) == 0 {
		return errors.New("stripe: malformed signature header")
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return errors.New("stripe: malformed signature timestamp")
	}
	if d := now.Sub(time.Unix(sec, 0)); d > tolerance || d < -tolerance {
		return errors.New("stripe: signature timestamp outside tolerance")
	}
	want := []byte(mac(c.secret, ts, body))
	for _, s := range sigs {
		if hmac.Equal([]byte(s), want) {
			return nil
		}
	}
	return errors.New("stripe: signature mismatch")
}

type Subscription struct {
	ID, Customer, Status string
	PeriodEnd            time.Time
	CancelAtPeriodEnd    bool
	UserID               int64 // from metadata; zero if absent
}

type Checkout struct {
	Customer, Subscription string
	UserID                 int64 // from client_reference_id; zero if absent
}

// Event is the part of a Stripe event the webhook acts on. Types it does
// not handle parse to an id and a type only, so they can be acknowledged.
type Event struct {
	ID, Type     string
	Subscription *Subscription
	Checkout     *Checkout
}

func ParseEvent(body []byte) (Event, error) {
	var raw struct {
		ID   string `json:"id"`
		Type string `json:"type"`
		Data struct {
			Object json.RawMessage `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil || raw.ID == "" || raw.Type == "" {
		return Event{}, errors.New("stripe: malformed event")
	}
	ev := Event{ID: raw.ID, Type: raw.Type}
	switch {
	case strings.HasPrefix(raw.Type, "customer.subscription."):
		var o struct {
			ID                string            `json:"id"`
			Customer          string            `json:"customer"`
			Status            string            `json:"status"`
			CurrentPeriodEnd  int64             `json:"current_period_end"`
			CancelAtPeriodEnd bool              `json:"cancel_at_period_end"`
			Metadata          map[string]string `json:"metadata"`
			// Newer API versions carry the period on the items instead.
			Items struct {
				Data []struct {
					CurrentPeriodEnd int64 `json:"current_period_end"`
				} `json:"data"`
			} `json:"items"`
		}
		if err := json.Unmarshal(raw.Data.Object, &o); err != nil {
			return Event{}, errors.New("stripe: malformed subscription")
		}
		if o.CurrentPeriodEnd == 0 && len(o.Items.Data) > 0 {
			o.CurrentPeriodEnd = o.Items.Data[0].CurrentPeriodEnd
		}
		uid, _ := strconv.ParseInt(o.Metadata["user_id"], 10, 64)
		ev.Subscription = &Subscription{
			ID: o.ID, Customer: o.Customer, Status: o.Status,
			PeriodEnd: time.Unix(o.CurrentPeriodEnd, 0).UTC(), CancelAtPeriodEnd: o.CancelAtPeriodEnd, UserID: uid,
		}
	case raw.Type == "checkout.session.completed":
		var o struct {
			Customer          string `json:"customer"`
			Subscription      string `json:"subscription"`
			ClientReferenceID string `json:"client_reference_id"`
		}
		if err := json.Unmarshal(raw.Data.Object, &o); err != nil {
			return Event{}, errors.New("stripe: malformed checkout session")
		}
		uid, _ := strconv.ParseInt(o.ClientReferenceID, 10, 64)
		ev.Checkout = &Checkout{Customer: o.Customer, Subscription: o.Subscription, UserID: uid}
	}
	return ev, nil
}

// PlanStatus maps Stripe's subscription status onto ours.
func PlanStatus(stripeStatus string) string {
	switch stripeStatus {
	case "active", "trialing":
		return "active"
	case "past_due":
		return "past_due"
	default:
		return "canceled"
	}
}
