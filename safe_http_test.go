package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestIsPublicIP(t *testing.T) {
	tests := map[string]bool{
		"8.8.8.8":              true,
		"2606:4700:4700::1111": true,
		"127.0.0.1":            false,
		"10.0.0.1":             false,
		"172.16.0.1":           false,
		"192.168.1.1":          false,
		"169.254.169.254":      false, // cloud metadata service
		"100.64.0.1":           false,
		"0.0.0.0":              false,
		"255.255.255.255":      false,
		"224.0.0.1":            false,
		"::1":                  false,
		"::":                   false,
		"fe80::1":              false,
		"fd00::1":              false,
		"::ffff:127.0.0.1":     false,
		"::ffff:8.8.8.8":       true,
		"64:ff9b::7f00:1":      false,
		"2002:7f00:1::":        false,
	}
	for addr, want := range tests {
		if got := isPublicIP(netip.MustParseAddr(addr)); got != want {
			t.Errorf("isPublicIP(%s) = %v, want %v", addr, got, want)
		}
	}
}

func TestURLToFeedBlocksInternalAddresses(t *testing.T) {
	reached := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.Write([]byte("<rss><channel></channel></rss>"))
	}))
	defer srv.Close()

	// The second URL checks the address after a hostname lookup.
	for _, u := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)} {
		_, err := urlToFeed(u)
		if err == nil || !strings.Contains(err.Error(), "non-public address") {
			t.Errorf("urlToFeed(%s) error = %v, want non-public address error", u, err)
		}
	}
	if reached {
		t.Error("the internal server received a request")
	}
}

func TestValidateFeedURL(t *testing.T) {
	tests := map[string]bool{
		"https://example.com/rss.xml": true,
		"http://example.com/rss.xml":  true,
		"":                            false,
		"example.com/rss.xml":         false,
		"file:///etc/passwd":          false,
		"ftp://example.com/rss.xml":   false,
		"https:///rss.xml":            false,
	}
	for u, valid := range tests {
		if err := validateFeedURL(u); (err == nil) != valid {
			t.Errorf("validateFeedURL(%q) error = %v, want valid = %v", u, err, valid)
		}
	}
}
