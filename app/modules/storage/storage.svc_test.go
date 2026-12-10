package storage

import "testing"

func TestSafeContentType(t *testing.T) {
	cases := map[string]string{
		"<html><script>alert(1)</script>": "application/octet-stream",
		"<?xml version=\"1.0\"?><svg/>":   "application/octet-stream",
		"\x89PNG\r\n\x1a\n":               "image/png",
		"%PDF-1.4":                        "application/pdf",
	}
	for in, want := range cases {
		if got := SafeContentType([]byte(in)); got != want {
			t.Errorf("SafeContentType(%q) = %q, want %q", in, got, want)
		}
	}
}
