package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func getHTML(rawURL string) (string, error) {
	request, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", err
	}

	request.Header.Set("User-Agent", "Mozilla/5.0")

	client := http.DefaultClient
	resp, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 400 {
		return "", fmt.Errorf("error fetching url: %s", rawURL)
	}

	contentType := resp.Header.Get("content-type")
	if !strings.HasPrefix(contentType, "text/html") {
		return "", fmt.Errorf("invalid response from url (%s): %s", contentType, rawURL)
	}

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(buf), nil
}
