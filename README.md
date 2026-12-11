# Build a Web Scraper in Go

A Boot.dev guided project: a command-line web crawler that maps the
internal links of a website and writes a JSON report of every page it
finds — its URL, heading, first paragraph, outgoing links, and images.

Built with Go, goquery (HTML parsing/querying), and goroutines with a
channel semaphore for bounded concurrency. This is the Go counterpart
of the TypeScript version (see `bootdev-web-crawler-typescript`).

## Setup

Requires Go (see `go.mod` for the version used):

```sh
go mod download   # or just build — dependencies are fetched automatically
```

## Usage

```sh
go run . <URL> [maxConcurrency] [maxPages]
```

For example:

```sh
go run . https://learnwebscraping.dev/practice/ecommerce/ 3 25
```

- `<URL>` — the page to start crawling from (only pages on the same
  host are followed)
- `maxConcurrency` — maximum simultaneous fetches (default 5)
- `maxPages` — maximum number of pages to visit (default 100)

The crawler prints each page as it visits it and once per page in the
report, and writes the results to `report.json` in the current
directory: a JSON array of page objects (`url`, `heading`,
`first_paragraph`, `outgoing_links`, `image_urls`), sorted by URL.

To build a standalone binary instead:

```sh
go build -o crawler && ./crawler <URL> [maxConcurrency] [maxPages]
```

## Tests

```sh
go test ./...        # all tests
go test ./... -v     # verbose
go vet ./...
```

## Course outline

This repo is a from-scratch redo of Boot.dev's
[Build a Web Scraper in Go](https://www.boot.dev/courses/build-web-scraper-golang)
guided project (13 lessons, 4 chapters), written after completing the
TypeScript version. Odd-numbered chapters build the pieces; the last
lesson of each chapter is a quiz or a submission to a public
repository. All code lives in a single `main` package at the repo
root, one file per concern.

### Ch. 1 — Setup: the individual pieces

| Lesson | What it adds | Where it lives |
|---|---|---|
| Welcome | Go toolchain check (`go version`) | — |
| Golang Setup | `main.go` ("Hello, World!"), Go module, `crawler` binary gitignored | `main.go`, `go.mod`, `.gitignore` |
| Normalize URLs | `normalizeURL()` — strips scheme/trailing slash so "the same page" compares equal; table-driven tests | `normalize_url.go`, `normalize_url_test.go` |
| Extract Page Content | `getHeadingFromHTML()` (h1 → h2 fallback), `getFirstParagraphFromHTML()` (`<main>`-first) via goquery | `page_content.go`, `page_content_test.go` |
| Extract Links and Images | `getURLsFromHTML()` / `getImagesFromHTML()` — resolve relative URLs against the page URL | `urls_from_html.go`, `urls_from_html_test.go` |
| Structure Page Data | `extractPageData()` + the `PageData` struct (`URL`, `Heading`, `FirstParagraph`, `OutgoingLinks`, `ImageURLs`) | `extract_page_data.go`, `extract_page_data_test.go` |

### Ch. 2 — Crawling: sequential recursion

| Lesson | What it adds |
|---|---|
| Main | CLI argument handling in `main.go` ("no website provided" / "too many arguments provided", `starting crawl of: <URL>`) |
| Get HTML | `getHTML()` — `http.Client` with a `BootCrawler/1.0` user-agent, error/non-HTML guards (`get_html.go`) |
| Adding Recursion *(quiz)* | `crawlPage()` recurses over same-host links, counting visits in a `map[string]int` (superseded in Ch. 3) |

### Ch. 3 — Concurrency: goroutines with limits

| Lesson | What it adds |
|---|---|
| Concurrency *(quiz)* | `config` struct shared by goroutines (pages map, base URL, mutex, semaphore channel, wait group); each page spawns a goroutine, acquires the semaphore, stores its `PageData`, and recurses over `OutgoingLinks`. `pages` now stores page data instead of counts |
| Max Pages | `maxPages` field guards the crawl (checked against the pages map and the visited set); concurrency and page cap become CLI arguments (`go run . <URL> <maxConcurrency> <maxPages>`) |

### Ch. 4 — Reporting: real page data out

| Lesson | What it adds |
|---|---|
| JSON Report | JSON tags on `PageData`; `writeJSONReport()` sorts map keys, marshals with 2-space indent, writes `report.json` (`json_report.go`). Note: unlike the TS version there is no separate "Collecting Page Data" lesson — the concurrency refactor already stores `PageData` |
| Submit the Link to Your Repository! | This public repo, submitted on the lesson page |

### How the final code is organized

- `main.go` — CLI entry point: parses
  `go run . <URL> [maxConcurrency] [maxPages]`, builds the `config`,
  runs the crawl, prints one line per page, and writes `report.json`.
- `crawl.go` — the `config` struct and concurrent `crawlPage`. It owns
  the shared state: `pages` (normalized URL → `PageData`), `baseURL`,
  `mu` (mutex), `concurrencyControl` (buffered channel used as a
  semaphore, sized by `maxConcurrency`), `wg` (wait group), `visited`
  (dedup set, so a URL is fetched at most once even if many goroutines
  discover it), and `maxPages`.
- `normalize_url.go`, `page_content.go`, `urls_from_html.go`,
  `extract_page_data.go` — the pure helpers, each with table-driven
  tests (≥3 cases per function, per the course assignments).
- `get_html.go` — the HTTP fetch with status/content-type guards.
- `json_report.go` — deterministic (sorted) JSON report writing.

Data flow: `main` → `config.crawlPage(baseURL)` spawns a goroutine per
page → semaphore acquire → `getHTML` → `extractPageData` → store in
`pages` under the mutex → recurse over `OutgoingLinks` (bounded by the
semaphore and `maxPages`) → `wg.Wait()` in `main` →
`writeJSONReport`.

Concurrency pattern (per the course tips): `wg.Add(1)` happens before
spawning each goroutine; inside the goroutine the semaphore send is
the first blocking step, and both a semaphore receive and `wg.Done()`
are deferred so slots are released even on early return. All recursive
calls share one wait group, waited on once in `main`.

## Credits

Boot.dev guided project “Build a Web Scraper in Go”.
