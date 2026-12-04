package ua

import (
	"net/http/httptest"
	"testing"
)

func TestMaskIP(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"95.165.12.44", "95.165.12.***"},
		{"::ffff:95.165.12.44", "95.165.12.***"},
		{"2001:0db8:85a3:0000:0000:8a2e:0370:7334", "2001:db8::***"},
		{"not-an-ip", "unknown"},
		{"", "unknown"},
	}

	for _, tc := range tests {
		if got := MaskIP(tc.in); got != tc.want {
			t.Errorf("MaskIP(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		ua   string
		want string
	}{
		{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			"Chrome · Windows",
		},
		{
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 YaBrowser/24.10.0.0 Safari/537.36",
			"Yandex · Windows",
		},
		{
			"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15",
			"Safari · macOS",
		},
		{
			"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1",
			"Safari · iOS",
		},
		{
			"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:132.0) Gecko/20100101 Firefox/132.0",
			"Firefox · Linux",
		},
		{
			"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
			"Chrome · Android",
		},
	}

	for _, tc := range tests {
		if got := Parse(tc.ua); got != tc.want {
			t.Errorf("Parse(%q) = %q, want %q", tc.ua, got, tc.want)
		}
	}
}

func TestIsBot(t *testing.T) {
	if !IsBot("") {
		t.Error("empty UA should be treated as bot")
	}
	if !IsBot("curl/8.5.0") {
		t.Error("curl should be treated as bot")
	}
	if !IsBot("github-camo (abc123)") {
		t.Error("github-camo should be treated as bot")
	}
	if IsBot("Mozilla/5.0 (X11; Linux x86_64) Firefox/132.0") {
		t.Error("Firefox should not be treated as bot")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/ping", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set("X-Real-IP", "10.0.0.2")
	req.Header.Set("X-Forwarded-For", "95.165.12.44, 10.0.0.2")

	if got := ClientIP(req); got != "95.165.12.44" {
		t.Fatalf("ClientIP() = %q, want 95.165.12.44", got)
	}
}
