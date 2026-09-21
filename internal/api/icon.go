package api

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// A site's favicon, served from our own origin.
//
// The browser used to ask icons.duckduckgo.com itself. Two things were wrong
// with that. A host with no icon answers 404 there WITH a body, a grey
// placeholder PNG, and an <img> draws any body that decodes: onError never
// fired, so the monogram fallback never ran and mem0.ai showed a grey arrow
// as its "logo". The status is the only thing that tells a miss from a hit,
// and no CORS header comes back, so a page cannot read it. And every visitor
// of a public rating announced the hosts on it to a third party.
//
// Here the status is ours to state: a miss is a bodiless 404, the <img> fails,
// and the monogram draws. The icon service sees this server, never a visitor.

// iconSource is a var so the test can stand a fake in for the icon service.
var iconSource = "https://icons.duckduckgo.com/ip3/"

// The host goes into an outbound URL, so it is checked by shape and never
// trusted: dotted DNS labels and nothing else. The request always goes to
// iconSource, so there is no address here for a caller to aim at.
var iconHostRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}$`)

// Raster types only. The body is served from our origin, and an SVG from our
// origin is a document that can carry script.
var iconTypes = map[string]bool{
	"image/png": true, "image/x-icon": true, "image/vnd.microsoft.icon": true,
	"image/jpeg": true, "image/gif": true, "image/webp": true, "image/avif": true,
}

const (
	iconMaxBytes = 128 << 10
	iconCacheMax = 256
)

type iconEntry struct {
	body  []byte // nil: the host has no icon
	ctype string
}

// ponytail: an unbounded-age map emptied whole when it fills, so at most
// iconCacheMax * iconMaxBytes (32MB) and an icon that changes is stale until
// the next deploy or flush. An LRU with a TTL if either ever matters.
var iconCache = struct {
	sync.Mutex
	m map[string]iconEntry
}{m: map[string]iconEntry{}}

var iconClient = &http.Client{Timeout: 5 * time.Second}

func (s *Server) icon(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.PathValue("host"))
	if len(host) > 253 || !iconHostRe.MatchString(host) {
		http.NotFound(w, r)
		return
	}
	iconCache.Lock()
	e, ok := iconCache.m[host]
	iconCache.Unlock()
	if !ok {
		// Only a cache miss spends an outbound request, so only a miss is
		// counted: a page of fifteen cached icons costs a visitor nothing.
		if !s.iconIP.allow(s.hashIP(r)) {
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		var err error
		if e, err = fetchIcon(r, host); err != nil {
			// The service is down, which is not a fact about this host, so
			// it is not cached. The monogram draws and the next visit asks again.
			http.NotFound(w, r)
			return
		}
		iconCache.Lock()
		if len(iconCache.m) >= iconCacheMax {
			iconCache.m = map[string]iconEntry{}
		}
		iconCache.m[host] = e
		iconCache.Unlock()
	}
	if e.body == nil {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", e.ctype)
	w.Header().Set("Cache-Control", "public, max-age=2592000")
	w.Write(e.body)
}

// fetchIcon returns an entry with a nil body for a host that has no usable
// icon, and an error only when the service itself could not be asked.
func fetchIcon(r *http.Request, host string) (iconEntry, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, iconSource+host+".ico", nil)
	if err != nil {
		return iconEntry{}, err
	}
	res, err := iconClient.Do(req)
	if err != nil {
		return iconEntry{}, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 500 {
		return iconEntry{}, io.ErrUnexpectedEOF
	}
	ctype, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";")
	ctype = strings.TrimSpace(strings.ToLower(ctype))
	if res.StatusCode != http.StatusOK || !iconTypes[ctype] {
		return iconEntry{}, nil
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, iconMaxBytes+1))
	if err != nil {
		return iconEntry{}, err
	}
	if len(body) == 0 || len(body) > iconMaxBytes {
		return iconEntry{}, nil
	}
	return iconEntry{body: body, ctype: ctype}, nil
}
