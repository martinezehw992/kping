package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"example.com", "https://example.com"},
		{"example.com/path?x=1", "https://example.com/path?x=1"},
		{"http://example.com", "http://example.com"},
		{"https://example.com", "https://example.com"},
		{"HTTP://example.com", "http://example.com"},
		{"Https://example.com", "https://example.com"},
		{"hTtP://example.com/Path", "http://example.com/Path"},
		{"hTtPs://Example.COM/Path?Q=Ab", "https://Example.COM/Path?Q=Ab"},
	}
	for _, c := range cases {
		if got := normalizeURL(c.input); got != c.want {
			t.Errorf("normalizeURL(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestCheckURLUppercaseScheme(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// The same reachable endpoint, written with an uppercase scheme, must be
	// checked as given instead of becoming https://HTTP://127.0.0.1:... and
	// failing.
	upper := strings.Replace(server.URL, "http://", "HTTP://", 1)
	result := checkURL(server.Client(), upper)
	if !result.Healthy || result.StatusCode != http.StatusOK {
		t.Errorf("checkURL(%q) = %+v, want healthy 200", upper, result)
	}
	if result.URL != server.URL {
		t.Errorf("checkURL(%q).URL = %q, want %q", upper, result.URL, server.URL)
	}
}
