package engine

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// The app names the engines too, and for months it named one more than any
// run asked: the landing sold "six AI assistants" and drew six marks while
// Default ran five, because nothing connected the page's copy to the list.
// spec/21 recorded it as an open item ("Fix the hero or turn Grok on") and it
// stayed open because nothing failed.
//
// This is that connection, the same one billing/mirror_test.go makes between
// billing.Plans and plan.ts: read the file, fail if the two disagree. An
// engine the app can draw that no run asks is a promise the product does not
// keep; an engine asked that the app cannot name renders as its raw key.
func TestTheEngineListMatchesTheApp(t *testing.T) {
	const path = "../../frontend/src/api.ts"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	block, ok := between(src, "export const engineLabel: Record<string, string> = {", "}")
	if !ok {
		t.Fatalf("%s has no engineLabel literal", path)
	}

	app := map[string]bool{}
	for _, part := range strings.Split(block, ",") {
		key, ok := between(part, "", ":")
		if key = strings.TrimSpace(key); key == "" || !ok {
			continue
		}
		app[key] = true
	}

	for _, name := range Names {
		if !app[name] {
			t.Errorf("%s must name %q: a run asks it, so the app has to have a label for it", path, name)
		}
	}
	for key := range app {
		if !contains(Names, key) {
			t.Errorf("%s names %q, which engine.Names does not run — the app would draw an assistant nobody asks", path, key)
		}
	}
	// And the count, spelled out, because the number is what the landing says
	// out loud and the number is what was wrong.
	if len(app) != len(Names) {
		t.Errorf("%s names %d engine(s), engine.Names runs %d", path, len(app), len(Names))
	}
	fmt.Fprintf(os.Stderr, "engines: %d (%s)\n", len(Names), strings.Join(Names, ", "))
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func between(s, open, close string) (string, bool) {
	i := 0
	if open != "" {
		i = strings.Index(s, open)
		if i < 0 {
			return "", false
		}
		i += len(open)
	}
	rest := s[i:]
	j := strings.Index(rest, close)
	if j < 0 {
		return "", false
	}
	return rest[:j], true
}
