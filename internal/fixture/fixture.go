// Package fixture records real HTTP exchanges to disk and replays them in
// tests, so the pipeline runs at zero API cost.
package fixture

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type Transport struct {
	Dir    string
	Record bool              // true: call Next and save; false: replay only
	Next   http.RoundTripper // used when Record is true
}

type entry struct {
	Method, URL, RequestBody string
	Status                   int
	ContentType              string
	Body                     string
}

func (t *Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
	}
	sum := sha256.Sum256(append([]byte(r.Method+" "+r.URL.Path+"\n"), body...))
	path := filepath.Join(t.Dir, r.URL.Host, hex.EncodeToString(sum[:8])+".json")

	if !t.Record {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("fixture: no recording for %s %s (%s)", r.Method, r.URL, path)
		}
		var e entry
		if err := json.Unmarshal(raw, &e); err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: e.Status, Header: http.Header{"Content-Type": {e.ContentType}},
			Body: io.NopCloser(bytes.NewReader([]byte(e.Body))), Request: r}, nil
	}

	res, err := t.Next.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	resBody, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, err
	}
	res.Body = io.NopCloser(bytes.NewReader(resBody))
	e := entry{r.Method, r.URL.String(), string(body), res.StatusCode, res.Header.Get("Content-Type"), string(resBody)}
	raw, _ := json.MarshalIndent(e, "", " ")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return res, os.WriteFile(path, raw, 0o644)
}
