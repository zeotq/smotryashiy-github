package ua

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}

func MaskIP(raw string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return "unknown"
	}

	addr = addr.Unmap()

	if addr.Is4() {
		b := addr.As4()
		return fmt.Sprintf("%d.%d.%d.***", b[0], b[1], b[2])
	}

	b := addr.As16()
	return fmt.Sprintf("%x:%x::***", uint16(b[0])<<8|uint16(b[1]), uint16(b[2])<<8|uint16(b[3]))
}

var botSignatures = []string{
	"bot", "crawler", "spider", "slurp", "mediapartners",
	"github-camo", "curl", "wget", "python-requests",
	"go-http-client", "headless", "uptime", "monitor", "preview",
}

func IsBot(rawUA string) bool {
	s := strings.ToLower(strings.TrimSpace(rawUA))
	if s == "" {
		return true
	}
	for _, sig := range botSignatures {
		if strings.Contains(s, sig) {
			return true
		}
	}
	return false
}

func Parse(rawUA string) string {
	s := strings.ToLower(rawUA)

	browser := detectBrowser(s)
	osName := detectOS(s)

	if osName == "" {
		return browser
	}
	return browser + " · " + osName
}

func detectBrowser(s string) string {
	switch {
	case strings.Contains(s, "yabrowser"):
		return "Yandex"
	case strings.Contains(s, "edg/") || strings.Contains(s, "edge/"):
		return "Edge"
	case strings.Contains(s, "opr/") || strings.Contains(s, "opera"):
		return "Opera"
	case strings.Contains(s, "firefox/") || strings.Contains(s, "fxios/"):
		return "Firefox"
	case strings.Contains(s, "chrome/") || strings.Contains(s, "crios/"):
		return "Chrome"
	case strings.Contains(s, "safari/"):
		return "Safari"
	default:
		return "Browser"
	}
}

func detectOS(s string) string {
	switch {
	case strings.Contains(s, "android"):
		return "Android"
	case strings.Contains(s, "iphone") || strings.Contains(s, "ipad") || strings.Contains(s, "ios"):
		return "iOS"
	case strings.Contains(s, "windows"):
		return "Windows"
	case strings.Contains(s, "macintosh") || strings.Contains(s, "mac os x"):
		return "macOS"
	case strings.Contains(s, "linux"):
		return "Linux"
	default:
		return ""
	}
}
