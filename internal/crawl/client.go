// Package crawl fetches a site's pages safely: strict hostname validation,
// SSRF-guarded dialing, robots.txt, bounded bodies.
package crawl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	UserAgent   = "GEOBot/0.1 (+https://geo.example)"
	maxBody     = 1 << 20
	pageTimeout = 10 * time.Second
)

var hostRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// Normalize turns user input into a bare lowercase hostname.
func Normalize(in string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(in))
	if len(s) > 300 {
		return "", errors.New("too long")
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	s, _, _ = strings.Cut(s, "/")
	s, _, _ = strings.Cut(s, "?")
	if h, _, err := net.SplitHostPort(s); err == nil {
		s = h
	}
	if len(s) > 253 || !hostRe.MatchString(s) || net.ParseIP(s) != nil {
		return "", errors.New("invalid domain")
	}
	return s, nil
}

func blockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || ip.IsInterfaceLocalMulticast() {
		return true
	}
	// CGNAT 100.64.0.0/10 and IPv4-mapped forms
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1]&0xc0 == 64 {
		return true
	}
	return false
}

type Client struct {
	http         *http.Client
	AllowPrivate bool // tests only: lets httptest servers on loopback be crawled
	// BotPace overrides the bot audit's one-request-per-second-per-host
	// pacing. Zero keeps it; tests lower it.
	BotPace time.Duration
	rdap    string // RDAP base URL; tests point it at a fake registry
}

func NewClient() *Client {
	c := &Client{rdap: rdapServer}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	tr := &http.Transport{
		// Resolve here and refuse private ranges, so redirects and DNS tricks
		// can never reach internal services.
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ip := range ips {
				if !c.AllowPrivate && blockedIP(ip.IP) {
					return nil, fmt.Errorf("refusing private address %s for %s", ip.IP, host)
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
		MaxIdleConns: 10, IdleConnTimeout: 30 * time.Second,
	}
	c.http = &http.Client{Transport: tr, Timeout: pageTimeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return nil
	}}
	return c
}

// get fetches a URL and returns up to maxBody bytes, the content type, or an error for non-2xx.
func (c *Client) get(ctx context.Context, url string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html,text/plain,application/xhtml+xml")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, "", fmt.Errorf("%s: status %d", url, res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	return b, res.Header.Get("Content-Type"), err
}
