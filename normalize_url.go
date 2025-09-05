package main

import (
	"net/url"
	"strings"
)

func normalizeURL(urlStr string) (string, error) {
	url, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}

	normalized := url.Host

	if strings.HasPrefix(normalized, "/") {
		normalized = normalized[2:]
	}

	if url.Path != "" {
		path := url.Path

		if strings.HasSuffix(path, "/") {
			path = path[:len(path)-1]
		}

		normalized += path
	}

	return normalized, nil
}
