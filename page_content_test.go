package main

import "testing"

func TestGetHeadingFromHTMLBasic(t *testing.T) {
	inputBody := "<html><body><h1>Test Title</h1></body></html>"
	actual := getHeadingFromHTML(inputBody)
	expected := "Test Title"
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetHeadingFromHTMLFallbackToH2(t *testing.T) {
	inputBody := "<html><body><h2>Fallback Title</h2></body></html>"
	actual := getHeadingFromHTML(inputBody)
	expected := "Fallback Title"
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetHeadingFromHTMLPrefersH1(t *testing.T) {
	inputBody := "<html><body><h2>Second</h2><h1>First</h1></body></html>"
	actual := getHeadingFromHTML(inputBody)
	expected := "First"
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetHeadingFromHTMLNone(t *testing.T) {
	inputBody := "<html><body><p>Just a paragraph</p></body></html>"
	actual := getHeadingFromHTML(inputBody)
	expected := ""
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetFirstParagraphFromHTMLBasic(t *testing.T) {
	inputBody := "<html><body><p>First paragraph.</p><p>Second.</p></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "First paragraph."
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetFirstParagraphFromHTMLMainPriority(t *testing.T) {
	inputBody := `<html><body>
		<p>Outside paragraph.</p>
		<main>
			<p>Main paragraph.</p>
		</main>
	</body></html>`
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "Main paragraph."
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetFirstParagraphFromHTMLNestedFallback(t *testing.T) {
	inputBody := "<html><body><div><p>Nested paragraph.</p></div></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "Nested paragraph."
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetFirstParagraphFromHTMLNone(t *testing.T) {
	inputBody := "<html><body><h1>Title only</h1></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := ""
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}
