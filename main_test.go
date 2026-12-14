package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Second}
}

func TestProbeReportsStatusCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	code, ok := probe(testClient(), srv.URL, "GET")
	if !ok {
		t.Fatal("probe did not reach a server that is listening")
	}
	if code != http.StatusNoContent {
		t.Errorf("status = %d, want %d", code, http.StatusNoContent)
	}
}

func TestProbeReportsFailureOnClosedPort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	if _, ok := probe(testClient(), url, "GET"); ok {
		t.Error("probe reported a server that was shut down")
	}
}

func TestFormatResult(t *testing.T) {
	none := statusSet{}
	if got := formatResult("https://example.com", 200, false, none, none); got != "https://example.com" {
		t.Errorf("plain output = %q", got)
	}
	if got := formatResult("https://example.com", 200, true, none, none); got != "https://example.com [200]" {
		t.Errorf("status output = %q", got)
	}
}

func TestFormatResultFilters(t *testing.T) {
	match := statusSet{200: true, 301: true}
	filter := statusSet{404: true}

	if got := formatResult("https://a.example", 301, false, match, filter); got == "" {
		t.Error("301 is in -mc but was dropped")
	}
	if got := formatResult("https://a.example", 403, false, match, filter); got != "" {
		t.Error("403 is not in -mc but was printed")
	}
	if got := formatResult("https://a.example", 404, false, statusSet{}, filter); got != "" {
		t.Error("404 is in -fc but was printed")
	}
	if got := formatResult("https://a.example", 200, false, statusSet{}, filter); got == "" {
		t.Error("200 was dropped by an unrelated filter")
	}
}

func TestParseStatusSet(t *testing.T) {
	set, err := parseStatusSet("200, 301,404")
	if err != nil {
		t.Fatalf("parseStatusSet: %v", err)
	}
	if len(set) != 3 || !set.contains(301) {
		t.Errorf("set = %v", set)
	}
	if _, err := parseStatusSet("two hundred"); err == nil {
		t.Error("expected an error for a non-numeric code")
	}
	if _, err := parseStatusSet("999"); err == nil {
		t.Error("expected an error for a code that is not an HTTP status")
	}
	if set, err := parseStatusSet(""); err != nil || !set.empty() {
		t.Errorf("empty list should give an empty set, got %v %v", set, err)
	}
}

func TestWriteResultsSorts(t *testing.T) {
	var buf bytes.Buffer
	writeResults(&buf, []string{
		"https://b.example",
		"http://a.example",
		"https://a.example",
	})
	want := "http://a.example\nhttps://a.example\nhttps://b.example\n"
	if buf.String() != want {
		t.Errorf("output =\n%s\nwant\n%s", buf.String(), want)
	}
}
