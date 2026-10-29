---
title: A fixture article that proves the blog builds
dek: The smallest article the build accepts, used by the tests and never shipped.
date: 2026-10-01
updated: 2026-10-02
author: Test Author
---

This file exists so the blog's build step and the server's tests have an article to read that nobody is editing. It is not content. It is a fixture, and it lives under the scripts folder so the real build never sees it. The words below are here to clear the three hundred word gate that every article must pass, and they say plainly what each part of the page is for, so a reader who opens it by accident knows what they are looking at.

## What the page shows

An article page shows the title as the only top heading, then the dek, then the author and the date on one line. The body sits in a single column of about sixty eight characters, which is a comfortable measure for reading long text on a laptop and on a phone. Sections are second level headings like the one above this paragraph. A link to [the about page](/about) and a link to [an outside site](https://example.com) both render as ordinary links.

![A flat grey rectangle standing in for a chart in the fixture article.](/blog/fixture-article/figure.png "A caption under the figure, taken from the image title.")

## Code and tables

Code is set in the monospace face on the sunken surface colour. Inline code like `max_tokens` sits in the sentence, and a block keeps its own lines:

```go
func lastmod(p post) string {
	if p.Updated != "" {
		return p.Updated
	}
	return p.Date
}
```

A table can be wider than a phone, so it scrolls inside its own box and the page itself never scrolls sideways.

| Engine | Brands before | Brands after | Answers cut | Cost before | Cost after |
|---|---|---|---|---|---|
| Claude | 6.8 | 3.1 | 7 of 10 | 0.031 dollars | 0.019 dollars |
| Gemini | 8.4 | 7.0 | 8 of 10 | 0.022 dollars | 0.018 dollars |

## Why it has this many words

The build refuses an article under three hundred words, the same gate the prerendered marketing pages pass, because a page with a title and almost no text reads to a crawler as a shell. So this fixture carries enough plain sentences to pass that gate honestly, and the tests that read it check the word count on the page as served. If you change the gate, change this file too, and keep it dull: the tests should fail because of the code, never because a fixture said something interesting. That is the whole of what this article has to say, and it has now said it at the length the rules require, which is the only reason it runs this long. One more sentence makes the count safe against small edits to the paragraphs above, and this is that sentence, which ends the fixture.
