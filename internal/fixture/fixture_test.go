package fixture

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeRT struct{ calls int }

func (f *fakeRT) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls++
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"ok":true}`)), Request: r}, nil
}

func TestRecordThenReplay(t *testing.T) {
	dir := t.TempDir()
	next := &fakeRT{}
	rec := &Transport{Dir: dir, Record: true, Next: next}
	req, _ := http.NewRequest("POST", "https://api.example.com/v1/x", strings.NewReader(`{"q":"hi"}`))
	res, err := rec.RoundTrip(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatal(err, res)
	}
	io.ReadAll(res.Body)

	replay := &Transport{Dir: dir}
	req2, _ := http.NewRequest("POST", "https://api.example.com/v1/x", strings.NewReader(`{"q":"hi"}`))
	res2, err := replay.RoundTrip(req2)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res2.Body)
	if string(b) != `{"ok":true}` || res2.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("replay body %q", b)
	}
	if next.calls != 1 {
		t.Fatalf("network called %d times", next.calls)
	}
	req3, _ := http.NewRequest("POST", "https://api.example.com/v1/x", strings.NewReader(`{"q":"other"}`))
	if _, err := replay.RoundTrip(req3); err == nil {
		t.Fatal("missing fixture must error")
	}
}
