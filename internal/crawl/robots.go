package crawl

import "strings"

// AIBots are the crawlers whose robots.txt blocks hide a site from AI engines.
// OAI-SearchBot serves ChatGPT search; Google-Extended gates Gemini grounding.
var AIBots = []string{"GPTBot", "OAI-SearchBot", "PerplexityBot", "Google-Extended", "ClaudeBot"}

type rule struct {
	allow bool
	path  string
}

type robots struct {
	groups   map[string][]rule // lowercase agent -> rules
	sitemaps []string
}

// parseRobots is a minimal robots.txt parser: user-agent groups with
// Allow/Disallow prefix rules. Longest matching rule wins, as per the RFC.
func parseRobots(s string) *robots {
	r := &robots{groups: map[string][]rule{}}
	var agents []string
	lastWasAgent := false
	for _, line := range strings.Split(s, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if !lastWasAgent {
				agents = nil
			}
			agents = append(agents, strings.ToLower(v))
			lastWasAgent = true
			for _, a := range agents {
				if _, ok := r.groups[a]; !ok {
					r.groups[a] = nil
				}
			}
		case "allow", "disallow":
			lastWasAgent = false
			for _, a := range agents {
				r.groups[a] = append(r.groups[a], rule{k == "allow", v})
			}
		case "sitemap":
			lastWasAgent = false
			if len(r.sitemaps) < 5 {
				r.sitemaps = append(r.sitemaps, v)
			}
		default:
			lastWasAgent = false
		}
	}
	return r
}

func (r *robots) allowed(agent, path string) bool {
	rules, ok := r.groups[strings.ToLower(agent)]
	if !ok {
		rules = r.groups["*"]
	}
	best, allow := -1, true
	for _, ru := range rules {
		if ru.path == "" {
			continue
		}
		// On an equal-length match the allow wins (RFC 9309), which is what
		// lets an appended "Allow: /" group correct an existing disallow.
		if strings.HasPrefix(path, ru.path) && (len(ru.path) > best || (len(ru.path) == best && ru.allow)) {
			best, allow = len(ru.path), ru.allow
		}
	}
	return allow
}
