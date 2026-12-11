package main

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		{
			name:     "remove scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove http scheme",
			inputURL: "http://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove trailing slash",
			inputURL: "https://www.boot.dev/blog/path/",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove scheme and trailing slash",
			inputURL: "http://www.boot.dev/blog/path/",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "root path normalizes to just the host",
			inputURL: "https://www.boot.dev/",
			expected: "www.boot.dev",
		},
		{
			name:     "bare host",
			inputURL: "https://www.boot.dev",
			expected: "www.boot.dev",
		},
		{
			name:     "uppercase host is lowercased, path case preserved",
			inputURL: "https://WWW.BOOT.DEV/Blog/Path/",
			expected: "www.boot.dev/Blog/Path",
		},
		{
			name:     "query string and fragment are dropped",
			inputURL: "https://www.boot.dev/blog/path?page=2#top",
			expected: "www.boot.dev/blog/path",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
