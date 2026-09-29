package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	rdapServer  = "https://rdap.org/domain/"
	rdapMaxBody = 64 << 10
)

var rdapTimeout = 5 * time.Second

// Registered is the date the site's domain was registered, YYYY-MM-DD, from
// RDAP (spec/33 §1). Any failure is "": the date explains a score, it never
// holds one up.
func (c *Client) Registered(ctx context.Context, host string) string {
	domain := registrable(host)
	if domain == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, rdapTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.rdap+domain, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/rdap+json")
	hc := *c.http
	hc.CheckRedirect = func(_ *http.Request, via []*http.Request) error {
		if len(via) > 3 {
			return errors.New("too many redirects")
		}
		return nil
	}
	res, err := hc.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ""
	}
	var body struct {
		Events []struct{ EventAction, EventDate string }
	}
	if json.NewDecoder(io.LimitReader(res.Body, rdapMaxBody)).Decode(&body) != nil {
		return ""
	}
	for _, e := range body.Events {
		if e.EventAction != "registration" {
			continue
		}
		if t, err := time.Parse(time.RFC3339, e.EventDate); err == nil {
			return t.UTC().Format(time.DateOnly)
		}
	}
	return ""
}

// ponytail: the last two labels, wrong for .co.uk and friends; a public
// suffix list when a customer on one shows up.
func registrable(host string) string {
	labels := strings.Split(strings.TrimSuffix(host, "."), ".")
	if net.ParseIP(host) != nil || len(labels) < 2 {
		return ""
	}
	return strings.Join(labels[len(labels)-2:], ".")
}
