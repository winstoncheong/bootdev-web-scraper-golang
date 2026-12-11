package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteJSONReport(t *testing.T) {
	pages := map[string]PageData{
		"b.com": {URL: "https://b.com/", Heading: "B Title"},
		"a.com": {URL: "https://a.com/", Heading: "A Title"},
	}
	filename := filepath.Join(t.TempDir(), "report.json")

	if err := writeJSONReport(pages, filename); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("couldn't read report: %v", err)
	}
	var written []PageData
	if err := json.Unmarshal(data, &written); err != nil {
		t.Fatalf("report is not valid JSON: %v", err)
	}
	if len(written) != 2 {
		t.Fatalf("expected 2 pages, got %d", len(written))
	}
	if written[0].URL != "https://a.com/" || written[0].Heading != "A Title" {
		t.Errorf("expected a.com first (sorted), got %+v", written[0])
	}
	if written[1].URL != "https://b.com/" {
		t.Errorf("expected b.com second, got %+v", written[1])
	}
}
