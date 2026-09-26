-- Demo rating so the result and full-report pages can be viewed without API keys.
-- psql "$DATABASE_URL" -f testdata/demo-rating.sql  ->  /r/halden-demo
INSERT INTO free_ratings (slug, domain, email, ip_hash, status, cost_usd, finished_at, result)
VALUES ('halden-demo', 'haldenbikes.com', 'seed@example.org', 'seed', 'done', 0.41, now(), $json$
{"Domain":"haldenbikes.com",
 "Profile":{"name":"Halden Bikes","what":"Independent bike shop and custom gravel builder in Portland","category":"bike shop","location":"Portland, OR"},
 "Queries":["best road bike shop in portland","where to get a bike fitted near me","halden bikes vs river city bicycles"],
 "Answers":[
  {"engine":"chatgpt","query":"best road bike shop in portland","text":"Portland has several strong options. River City Bicycles is the largest and best stocked. Western Bikeworks is known for service. Halden Bikes is a smaller shop with a loyal following for custom builds.","cited_urls":["https://www.yelp.com/search?find_desc=bike+shop&find_loc=Portland","https://haldenbikes.com/"],"ran_at":"2026-09-07T22:00:00Z","cost_usd":0.02},
  {"engine":"chatgpt","query":"where to get a bike fitted near me","text":"For a professional bike fit in Portland, River City Bicycles and Cyclepath both offer Retul fitting.","cited_urls":["https://www.yelp.com/biz/river-city-bicycles-portland"],"ran_at":"2026-09-07T22:00:00Z","cost_usd":0.02},
  {"engine":"chatgpt","query":"halden bikes vs river city bicycles","text":"Halden Bikes focuses on custom gravel and road builds with hands-on service, while River City Bicycles is a large full-range retailer. Choose Halden for a bespoke build, River City for selection.","cited_urls":["https://haldenbikes.com/about","https://rivercitybicycles.com/"],"ran_at":"2026-09-07T22:00:00Z","cost_usd":0.02},
  {"engine":"gemini","query":"best road bike shop in portland","text":"Top picks: River City Bicycles, Western Bikeworks, and Sellwood Cycle Repair.","cited_urls":["https://www.reddit.com/r/Portland/comments/bikeshops"],"ran_at":"2026-09-07T22:00:00Z","cost_usd":0.015},
  {"engine":"gemini","query":"where to get a bike fitted near me","text":"Bike fitting services in Portland include River City Bicycles and Upper Echelon Fit.","cited_urls":[],"ran_at":"2026-09-07T22:00:00Z","cost_usd":0.015},
  {"engine":"gemini","query":"halden bikes vs river city bicycles","text":"River City Bicycles is a well-known Portland retailer. Halden Bikes appears to be a boutique builder, reportedly closed on Mondays and based in Beaverton.","cited_urls":["https://www.yelp.com/biz/halden-bikes-portland"],"ran_at":"2026-09-07T22:00:00Z","cost_usd":0.015},
  {"engine":"aio","query":"best road bike shop in portland","err":"aio: SERPER_API_KEY not configured"},
  {"engine":"aio","query":"where to get a bike fitted near me","err":"aio: SERPER_API_KEY not configured"},
  {"engine":"aio","query":"halden bikes vs river city bicycles","err":"aio: SERPER_API_KEY not configured"}],
 "Results":[
  {"Engine":"chatgpt","Query":"best road bike shop in portland","Mentioned":true,"Named":true,"Cited":true,"Recommended":false,"Position":3,"Sentiment":"positive","Accuracy":"ok","Brands":["River City Bicycles","Western Bikeworks","Halden Bikes"]},
  {"Engine":"chatgpt","Query":"where to get a bike fitted near me","Mentioned":false,"Named":false,"Cited":false,"Recommended":false,"Sentiment":"neutral","Brands":["River City Bicycles","Cyclepath"]},
  {"Engine":"chatgpt","Query":"halden bikes vs river city bicycles","Mentioned":true,"Named":true,"Cited":true,"Recommended":true,"Position":1,"Sentiment":"positive","Accuracy":"ok","Brands":["Halden Bikes","River City Bicycles"]},
  {"Engine":"gemini","Query":"best road bike shop in portland","Mentioned":false,"Named":false,"Cited":false,"Recommended":false,"Sentiment":"neutral","Brands":["River City Bicycles","Western Bikeworks","Sellwood Cycle Repair"]},
  {"Engine":"gemini","Query":"where to get a bike fitted near me","Mentioned":false,"Named":false,"Cited":false,"Recommended":false,"Sentiment":"neutral","Brands":["River City Bicycles","Upper Echelon Fit"]},
  {"Engine":"gemini","Query":"halden bikes vs river city bicycles","Mentioned":true,"Named":true,"Cited":false,"Recommended":false,"Position":2,"Sentiment":"neutral","Accuracy":"partial","Brands":["River City Bicycles","Halden Bikes"]},
  {"Engine":"aio","Query":"best road bike shop in portland","Missing":true},
  {"Engine":"aio","Query":"where to get a bike fitted near me","Missing":true},
  {"Engine":"aio","Query":"halden bikes vs river city bicycles","Missing":true}],
 "Overall":{"Score":52,"MentionRate":0.5,"Position":0.75,"Accuracy":0.83,"Signals":0.5,"Attempted":6,"Mentioned":3,"Named":3,"Recommended":1,"RecommendedRate":0.17,"Cited":2,"CitationRate":0.33,"ExternalShare":0.75,"Searched":5,"Unreliable":false},
 "PerEngine":[{"Engine":"chatgpt","Score":66,"Attempted":3,"Mentioned":2,"Named":2,"Recommended":1,"Cited":2,"Searched":3},{"Engine":"gemini","Score":38,"Attempted":3,"Mentioned":1,"Named":1,"Recommended":0,"Cited":0,"Searched":2},{"Engine":"aio","Score":0,"Attempted":0,"Mentioned":0,"Unreliable":true}],
 "ShareOfVoice":[
  {"Brand":"Halden Bikes","Own":true,"ByEngine":{"chatgpt":2,"gemini":1},"Total":3},
  {"Brand":"River City Bicycles","Own":false,"ByEngine":{"chatgpt":3,"gemini":2},"Total":5},
  {"Brand":"Western Bikeworks","Own":false,"ByEngine":{"chatgpt":1,"gemini":1},"Total":2},
  {"Brand":"Sellwood Cycle Repair","Own":false,"ByEngine":{"gemini":1},"Total":1},
  {"Brand":"Cyclepath","Own":false,"ByEngine":{"chatgpt":1},"Total":1},
  {"Brand":"Upper Echelon Fit","Own":false,"ByEngine":{"gemini":1},"Total":1}],
 "Competitors":[{"Name":"River City Bicycles","Mentions":5},{"Name":"Western Bikeworks","Mentions":2},{"Name":"Sellwood Cycle Repair","Mentions":1},{"Name":"Cyclepath","Mentions":1},{"Name":"Upper Echelon Fit","Mentions":1}],
 "Sources":[{"Host":"yelp.com","Count":4},{"Host":"haldenbikes.com","Count":2,"Own":true},{"Host":"reddit.com","Count":1},{"Host":"rivercitybicycles.com","Count":1}],
 "Fixes":[
  {"Category":"technical","Title":"Unblock GPTBot in robots.txt","Detail":"Your robots.txt disallows these AI crawlers, so those engines cannot read your site at all. Remove the Disallow rules for them."},
  {"Category":"presence","Title":"Get listed on the sources engines cite: yelp.com, reddit.com","Detail":"These are the pages engines read before answering your buyers' questions. Being mentioned there is the fastest way to be recommended."},
  {"Category":"technical","Title":"Publish /llms.txt","Detail":"A short markdown summary of your business and key pages at /llms.txt is read by AI crawlers as a site guide."},
  {"Category":"entity","Title":"Correct facts engines get wrong about you","Detail":"Some answers describe you inaccurately. State prices, features and location plainly on your site so engines stop guessing."}],
 "Signals":{"JSONLD":true,"LLMsTxt":false,"EntityPage":true,"AICrawlersAllowed":false},
 "BlockedAIBots":["GPTBot"],
 "CostUSD":0.41,
 "Duration":97000000000}
$json$::jsonb)
ON CONFLICT (slug) DO UPDATE SET result = EXCLUDED.result, status = 'done';
