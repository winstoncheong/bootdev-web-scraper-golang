package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com",
		Heading:        "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataFallbacks(t *testing.T) {
	inputURL := "https://crawler-test.com/page"
	inputBody := `<html><body><h2>Sub Title</h2><p>Only paragraph.</p></body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com/page",
		Heading:        "Sub Title",
		FirstParagraph: "Only paragraph.",
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataEmptyPage(t *testing.T) {
	inputURL := "https://crawler-test.com/blank"
	inputBody := `<html><body></body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com/blank",
		Heading:        "",
		FirstParagraph: "",
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataRelativeResolution(t *testing.T) {
	inputURL := "https://crawler-test.com/blog/post"
	inputBody := `<html><body>
        <h1>Post</h1><p>Text.</p>
        <a href="../about">About</a>
        <img src="images/pic.png" alt="Pic">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com/blog/post",
		Heading:        "Post",
		FirstParagraph: "Text.",
		OutgoingLinks:  []string{"https://crawler-test.com/about"},
		ImageURLs:      []string{"https://crawler-test.com/blog/images/pic.png"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}
