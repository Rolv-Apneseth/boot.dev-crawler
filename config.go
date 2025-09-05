package main

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

type config struct {
	maxPages           int
	pages              map[string]int
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	errs               *errgroup.Group
}

func newConfig(url *url.URL, maxConcurrency, maxPages int) config {
	return config{
		maxPages:           maxPages,
		pages:              map[string]int{},
		baseURL:            url,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		errs:               &errgroup.Group{},
	}
}

func (cfg *config) addPageVisit(normalRaw string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	_, ok := cfg.pages[normalRaw]
	if !ok {
		cfg.pages[normalRaw] = 1
		return true
	} else {
		cfg.pages[normalRaw] += 1
		return false
	}
}

func (cfg *config) crawlPage(rawBaseURL, rawCurrentURL string) error {
	cfg.concurrencyControl <- struct{}{}
	defer func() { <-cfg.concurrencyControl }()

	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return nil
	}
	cfg.mu.Unlock()

	normalRaw, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return err
	}
	normalBase, err := normalizeURL(rawBaseURL)
	if err != nil {
		return err
	}

	if !strings.HasPrefix(normalRaw, normalBase) {
		return nil
	}

	firstTime := cfg.addPageVisit(normalRaw)

	if !firstTime {
		return nil
	}

	fmt.Printf("starting crawl of: %s\n", rawCurrentURL)

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		return nil
	}

	fmt.Printf("getting urls from: %s\n", rawCurrentURL)

	urls, err := getURLsFromHTML(html, rawBaseURL)
	for _, u := range urls {
		cfg.errs.Go(func() error { return cfg.crawlPage(rawBaseURL, u) })
	}

	return nil
}
