package main

import (
	"net/url"
	"strings"
)

func normalizeURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	hostPath := strings.ToLower(parsedURL.Host) + parsedURL.Path
	return strings.TrimRight(hostPath, "/"), nil
}
