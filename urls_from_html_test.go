package main

import (
	"net/url"
	"reflect"
	"testing"
)

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("couldn't parse input URL: %v", err)
	}
	return parsed
}

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"https://crawler-test.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLRelative(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="/path/one"><span>Boot.dev</span></a></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"https://crawler-test.com/path/one"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLFindsAllAnchors(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
		<a href="/one">One</a>
		<a href="https://other.com/two">Two</a>
		<a href="/three">Three</a>
	</body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{
		"https://crawler-test.com/one",
		"https://other.com/two",
		"https://crawler-test.com/three",
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLSkipsMissingHref(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a name="anchor">No href</a><a href="/real">Real</a></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"https://crawler-test.com/real"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLNone(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><p>No links</p></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLRelative(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><img src="/logo.png" alt="Logo"></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"https://crawler-test.com/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLFindsAll(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
		<img src="/a.jpg" alt="A">
		<img src="https://other.com/b.jpg" alt="B">
	</body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{
		"https://crawler-test.com/a.jpg",
		"https://other.com/b.jpg",
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLSkipsMissingSrc(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><img alt="Missing src"><img src="/ok.png" alt="OK"></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"https://crawler-test.com/ok.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLNone(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><p>No images</p></body></html>`

	baseURL := mustParseURL(t, inputURL)
	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}
