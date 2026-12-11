package main

import (
	"fmt"
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	visited            map[string]bool
	maxPages           int
}

func (cfg *config) addPageVisit(normalizedURL string) (shouldVisit bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	if cfg.visited[normalizedURL] {
		return false
	}
	if len(cfg.visited) >= cfg.maxPages {
		return false
	}
	cfg.visited[normalizedURL] = true
	return true
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.mu.Lock()
	reachedMaxPages := len(cfg.pages) >= cfg.maxPages
	cfg.mu.Unlock()
	if reachedMaxPages {
		return
	}
	cfg.wg.Add(1)
	go func() {
		defer cfg.wg.Done()
		cfg.concurrencyControl <- struct{}{}
		defer func() { <-cfg.concurrencyControl }()

		currentURL, err := url.Parse(rawCurrentURL)
		if err != nil {
			return
		}
		if currentURL.Hostname() != cfg.baseURL.Hostname() {
			return
		}

		normalizedURL, err := normalizeURL(rawCurrentURL)
		if err != nil {
			return
		}
		if !cfg.addPageVisit(normalizedURL) {
			return
		}

		fmt.Printf("Actively crawling: %s\n", rawCurrentURL)
		html, err := getHTML(rawCurrentURL)
		if err != nil {
			fmt.Printf("error fetching %s: %v\n", rawCurrentURL, err)
			return
		}

		data := extractPageData(html, rawCurrentURL)
		cfg.mu.Lock()
		cfg.pages[normalizedURL] = data
		cfg.mu.Unlock()

		for _, nextURL := range data.OutgoingLinks {
			cfg.crawlPage(nextURL)
		}
	}()
}
