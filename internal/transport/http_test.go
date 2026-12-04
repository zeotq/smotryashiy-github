package transport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeotq/smotryashiy-github/internal/storage"
)

type mockStore struct {
	visitors []storage.Visitor
	total    int64
}

func (m *mockStore) Add(v storage.Visitor) error {
	m.visitors = append([]storage.Visitor{v}, m.visitors...)
	m.total++
	return nil
}

func (m *mockStore) Recent(limit int) ([]storage.Visitor, int64) {
	if limit > len(m.visitors) {
		limit = len(m.visitors)
	}
	return m.visitors[:limit], m.total
}

func TestHandlePing_RealUserAndBot(t *testing.T) {
	store := &mockStore{}
	h := New(store, "https://github.com/zeotq").Routes()

	// Запрос от реального браузера
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-Real-IP", "95.165.12.44")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Firefox/132.0")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://github.com/zeotq" {
		t.Fatalf("unexpected Location: %q", loc)
	}
	if store.total != 1 || store.visitors[0].IP != "95.165.12.***" || store.visitors[0].UserAgent != "Firefox · Linux" {
		t.Fatalf("unexpected stored visitor: %+v", store.visitors)
	}

	// Запрос от бота - редирект есть, но запись не добавляется
	botReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	botReq.Header.Set("User-Agent", "curl/8.5.0")
	botRec := httptest.NewRecorder()

	h.ServeHTTP(botRec, botReq)

	if botRec.Code != http.StatusFound {
		t.Fatalf("expected 302 for bot, got %d", botRec.Code)
	}
	if store.total != 1 {
		t.Fatalf("bot request should not be recorded, got total=%d", store.total)
	}
}

func TestHandleTerminalSVG(t *testing.T) {
	store := &mockStore{
		total: 7,
		visitors: []storage.Visitor{
			{IP: "95.165.12.***", UserAgent: "Chrome · Windows"},
		},
	}
	h := New(store, "https://github.com/zeotq").Routes()

	req := httptest.NewRequest(http.MethodGet, "/terminal.svg?theme=light", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "image/svg+xml") {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Fatalf("expected no-store Cache-Control, got %q", cc)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "95.165.12.***") || !strings.Contains(body, "#ffffff") {
		t.Fatalf("unexpected SVG body:\n%s", body)
	}
}
