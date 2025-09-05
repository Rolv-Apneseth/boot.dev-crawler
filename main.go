package main

import (
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	args := os.Args

	if len(args) <= 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	url, err := url.Parse(os.Args[1])
	if err != nil {
		fmt.Println("invalid URL")
		os.Exit(1)
	}
	urlStr := url.String()

	maxConcurrency := 5
	if len(args) > 2 {
		maxConcurrency, err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("invalid max concurrency value")
			os.Exit(1)
		}
	}

	maxPages := 50
	if len(args) > 3 {
		maxPages, err = strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("invalid max pages value")
			os.Exit(1)
		}
	}

	conf := newConfig(url, maxConcurrency, maxPages)
	conf.errs.Go(func() error { return conf.crawlPage(urlStr, urlStr) })

	err = conf.errs.Wait()
	if err != nil {
		fmt.Printf("\nerror: %s", err)
		os.Exit(1)
	}

	printReport(conf.pages, urlStr)
}

func printReport(pages map[string]int, baseURL string) {
	type kv struct {
		Key   string
		Value int
	}

	ss := []kv{}
	for k, v := range pages {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(a, b int) bool {
		if ss[a].Value > ss[b].Value {
			return true
		}
		if ss[a].Value < ss[b].Value {
			return false
		}

		return ss[a].Key < ss[b].Key
	})

	fmt.Println("=============================")
	fmt.Printf("  REPORT for %s\n", baseURL)
	fmt.Println("=============================")

	for _, kv := range ss {
		split := strings.SplitN(kv.Key, "/", 2)

		url := baseURL
		if len(split) > 1 {
			url += "/" + split[1]
		}

		fmt.Printf("Found %d internal links to %s\n", kv.Value, url)
	}
}
