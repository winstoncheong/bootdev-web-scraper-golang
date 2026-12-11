package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	baseURL := args[0]

	maxConcurrency := 5
	if len(args) >= 2 {
		parsed, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("maxConcurrency must be an integer")
			os.Exit(1)
		}
		maxConcurrency = parsed
	}
	maxPages := 100
	if len(args) >= 3 {
		parsed, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("maxPages must be an integer")
			os.Exit(1)
		}
		maxPages = parsed
	}

	fmt.Printf("starting crawl of: %s\n", baseURL)

	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil {
		fmt.Printf("error parsing base URL %s: %v\n", baseURL, err)
		os.Exit(1)
	}

	cfg := config{
		pages:              map[string]PageData{},
		baseURL:            parsedBaseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		visited:            map[string]bool{},
		maxPages:           maxPages,
	}

	cfg.crawlPage(baseURL)
	cfg.wg.Wait()

	for _, page := range cfg.pages {
		fmt.Printf("%s - %s\n", page.URL, page.Heading)
	}

	if err := writeJSONReport(cfg.pages, "report.json"); err != nil {
		fmt.Printf("error writing report: %v\n", err)
		os.Exit(1)
	}
}
