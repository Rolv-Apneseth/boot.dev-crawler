package main

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func getURLsFromHTML(htmlBody, rawBaseURL string) ([]string, error) {
	r := strings.NewReader(htmlBody)

	node, err := html.Parse(r)
	if err != nil {
		return nil, err
	}

	anchors := findAnchors(node, []*html.Node{})
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, err
	}

	links := []string{}
	for _, n := range anchors {
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				hrefURL, err := url.Parse(attr.Val)
				if err != nil {
					continue
				}

				resolvedURL := baseURL.ResolveReference(hrefURL)

				// Check if the link is internal
				if resolvedURL.Scheme == "" || resolvedURL.Host == baseURL.Host {
					links = append(links, resolvedURL.String())
				}

				links = append(links, attr.Val)
			}
		}
	}

	for i, l := range links {
		if strings.HasPrefix(l, "/") {
			links[i] = rawBaseURL + l
		}
	}

	return links, nil
}

func findAnchors(n *html.Node, nodes []*html.Node) []*html.Node {
	if n.Type == html.ElementNode && n.Data == "a" {
		nodes = append(nodes, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		nodes = findAnchors(c, nodes)
	}
	return nodes
}
