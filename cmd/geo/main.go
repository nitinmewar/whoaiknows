// geo: CLI and server for the GEO Engine.
//
//	geo query -engine chatgpt "best crm for small teams"
//	geo crawl example.com
//	geo rate  example.com [-json]
//	geo serve
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"geo/internal/crawl"
	"geo/internal/db"
	"geo/internal/engine"
	"geo/internal/fixture"
	"geo/internal/llm"
	"geo/internal/rating"
)

func main() {
	loadDotEnv()
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: geo query|crawl|rate|serve|enqueue|mailpreview ...")
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "query":
		err = cmdQuery(args)
	case "crawl":
		err = cmdCrawl(args)
	case "rate":
		err = cmdRate(args)
	case "serve":
		err = serve()
	case "mailpreview":
		err = mailPreview(args)
	case "enqueue":
		err = enqueueRuns()
	default:
		err = fmt.Errorf("unknown command %q", cmd)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func deps() rating.Deps {
	c := llm.New(os.Getenv("OPENROUTER_API_KEY"), env("GEO_JUDGE_MODEL", "openai/gpt-5.4-mini"))
	// Judging is hundreds of calls a run and nobody reads it; the analysis,
	// the prompts and the artifacts are the product, so they get the better
	// model. See spec/12.
	c.WriterModel = env("GEO_WRITER_MODEL", "anthropic/claude-sonnet-5")
	// The decider labels brands and sentiment instead of writing prose about
	// them; empty means no decider and every caller keeps today's behaviour
	// (spec/28).
	c.DeciderModel = env("GEO_DECIDER_MODEL", "typesafe/jev-1.13")
	if dir := os.Getenv("GEO_FIXTURES"); dir != "" {
		// Record real calls to disk, or replay them with no key and no cost.
		c.HTTP.Transport = &fixture.Transport{Dir: dir, Record: os.Getenv("GEO_RECORD") == "1", Next: http.DefaultTransport}
	}
	return rating.Deps{Crawler: crawl.NewClient(), LLM: c, Engines: engine.Default(c, os.Getenv("SERPER_API_KEY")), Concurrency: envInt("GEO_CONCURRENCY", 10)}
}

// loadDotEnv sets KEY=VALUE lines from ./.env when the variable is unset.
func loadDotEnv() {
	raw, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(raw), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
		if os.Getenv(k) == "" {
			os.Setenv(k, v)
		}
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func cmdQuery(args []string) error {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	name := fs.String("engine", "chatgpt", "chatgpt|gemini|perplexity|claude|aio")
	country := fs.String("country", "", "ISO 3166-1 alpha-2, e.g. IN; empty asks as the engine's default buyer")
	lang := fs.String("lang", "", "ISO 639-1, e.g. hi; empty leaves the reply language to the engine")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: geo query -engine chatgpt \"query\"")
	}
	d := deps()
	var e engine.Engine
	if *name == "aio" {
		e = engine.NewSerper(os.Getenv("SERPER_API_KEY"), d.LLM.HTTP)
	} else if m, ok := engine.Models[*name]; ok {
		e = engine.NewLLM(*name, m, d.LLM)
	} else {
		return fmt.Errorf("unknown engine %q", *name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	a, err := e.Ask(ctx, fs.Arg(0), engine.Market{Country: *country, Language: *lang})
	if err != nil {
		return err
	}
	return printJSON(a)
}

func cmdCrawl(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: geo crawl domain")
	}
	domain, err := crawl.Normalize(args[0])
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	d := deps()
	site, err := d.Crawler.Site(ctx, "https://"+domain, 11)
	if err != nil {
		return err
	}
	for i := range site.Pages {
		if len(site.Pages[i].Text) > 300 {
			site.Pages[i].Text = site.Pages[i].Text[:300] + "…"
		}
	}
	if err := printJSON(site); err != nil {
		return err
	}
	if d.LLM != nil && os.Getenv("OPENROUTER_API_KEY") != "" {
		p, err := d.LLM.Profile(ctx, site)
		if err != nil {
			return err
		}
		return printJSON(p)
	}
	return nil
}

var (
	countryRe = regexp.MustCompile(`^([A-Z]{2})?$`)
	langRe    = regexp.MustCompile(`^([a-z]{2})?$`)
)

func cmdRate(args []string) error {
	fs := flag.NewFlagSet("rate", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print full rating as JSON")
	country := fs.String("country", "", "ISO 3166-1 alpha-2, e.g. PL; empty is the engine's default buyer")
	lang := fs.String("lang", "", "ISO 639-1, e.g. pl; empty leaves the reply language to the engine")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: geo rate [-country XX] [-lang xx] domain")
	}
	// The market lands inside every engine prompt, so it is checked by shape here like in the API.
	if !countryRe.MatchString(*country) || !langRe.MatchString(*lang) {
		return fmt.Errorf("country is two upper-case letters, lang two lower-case letters")
	}
	domain, err := crawl.Normalize(fs.Arg(0))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	r, err := rating.Run(ctx, deps(), domain, rating.Options{Market: engine.Market{Country: *country, Language: *lang}, InferMarket: *country == ""})
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(r)
	}
	fmt.Printf("%s  score %d/100  (%s, $%.3f)%s\n", r.Domain, r.Overall.Score, r.Duration.Round(time.Second), r.CostUSD, unreliable(r.Overall.Unreliable))
	fmt.Printf("  mention %.0f%%  position %.2f  accuracy %.2f  signals %.2f\n", r.Overall.MentionRate*100, r.Overall.Position, r.Overall.Accuracy, r.Overall.Signals)
	engineCost := map[string]float64{}
	for _, a := range r.Answers {
		engineCost[a.Engine] += a.CostUSD
	}
	llmCost := r.CostUSD
	for _, e := range r.PerEngine {
		llmCost -= engineCost[e.Engine]
		fmt.Printf("  %-11s %3d  mentioned %d/%d  $%.3f%s\n", e.Engine, e.Score, e.Mentioned, e.Attempted, engineCost[e.Engine], unreliable(e.Unreliable))
	}
	fmt.Printf("  profile+queries+judge $%.3f\n", llmCost)
	fmt.Println("queries:")
	for _, q := range r.Queries {
		fmt.Println("  -", q)
	}
	fmt.Println("competitors:")
	for i, c := range r.Competitors {
		if i == 5 {
			break
		}
		fmt.Printf("  %-30s %d\n", c.Name, c.Mentions)
	}
	fmt.Println("sources:")
	for i, s := range r.Sources {
		if i == 10 {
			break
		}
		fmt.Printf("  %-40s %d\n", s.Host, s.Count)
	}
	fmt.Println("fixes:")
	for _, f := range r.Fixes {
		fmt.Printf("  [%s] %s\n", f.Category, f.Title)
	}
	var missing []string
	for _, a := range r.Answers {
		if a.Err != "" {
			missing = append(missing, a.Engine+": "+a.Err)
		}
	}
	if len(missing) > 0 {
		fmt.Printf("missing results: %d (first: %s)\n", len(missing), strings.SplitN(missing[0], "\n", 2)[0])
	}
	return nil
}

func unreliable(b bool) string {
	if b {
		return "  [unreliable]"
	}
	return ""
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// enqueueRuns queues one run for every paying site, and is the whole of what
// the scheduler does. railway.cron.json runs it weekly (Mondays 06:00 UTC);
// the serve process's worker does the runs. A site with a run already pending
// is skipped, so a double call cannot double-spend.
//
// It also sweeps the expired rows, because this is the scheduler that
// db.PurgeExpired has always claimed called it and nothing did. Until now
// every address that ever asked for a sign-in link was kept forever, next to
// every session that had already died. The retention the privacy policy
// describes is this line.
func enqueueRuns() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL not set")
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer d.Close()
	sites, err := d.ActiveSites(ctx)
	if err != nil {
		return err
	}
	queued := 0
	for _, s := range sites {
		if _, err := d.CreateRun(ctx, s.ID, "weekly"); err == nil {
			queued++
		} else if !errors.Is(err, db.ErrDuplicate) && !errors.Is(err, db.ErrTooSoon) {
			log.Printf("enqueue site %d: %v", s.ID, err)
		}
	}
	log.Printf("queued %d of %d paying sites", queued, len(sites))
	// After the queueing, and logged rather than returned: a failed sweep must
	// never be the reason a paid weekly run did not go out.
	if err := d.PurgeExpired(ctx); err != nil {
		log.Printf("purge expired: %v", err)
	}
	return nil
}
