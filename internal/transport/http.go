package transport

import (
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"github.com/zeotq/smotryashiy-github/internal/render"
	"github.com/zeotq/smotryashiy-github/internal/storage"
	"github.com/zeotq/smotryashiy-github/internal/ua"
)

type VisitorStore interface {
	Add(v storage.Visitor) error
	Recent(limit int) ([]storage.Visitor, int64)
}

type Handler struct {
	store       VisitorStore
	redirectURL string
	startedAt   time.Time
}

func New(store VisitorStore, redirectURL string) *Handler {
	return &Handler{
		store:       store,
		redirectURL: redirectURL,
		startedAt:   time.Now(),
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.handleHealth)
	mux.HandleFunc("GET /ping", h.handlePing)
	mux.HandleFunc("GET /terminal.svg", h.handleTerminalSVG)

	return recoverMiddleware(mux)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (h *Handler) handlePing(w http.ResponseWriter, r *http.Request) {
	rawUA := r.UserAgent()
	if !ua.IsBot(rawUA) {
		v := storage.Visitor{
			IP:        ua.MaskIP(ua.ClientIP(r)),
			UserAgent: ua.Parse(rawUA),
			Timestamp: time.Now().UTC(),
		}
		if err := h.store.Add(v); err != nil {
			slog.Error("failed to save visitor", "err", err)
		}
	}

	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, h.redirectURL, http.StatusFound)
}

func (h *Handler) handleTerminalSVG(w http.ResponseWriter, r *http.Request) {
	theme := r.URL.Query().Get("theme")
	visitors, total := h.store.Recent(5)

	entries := make([]render.Entry, len(visitors))
	for i, v := range visitors {
		entries[i] = render.Entry{
			IP:        v.IP,
			UserAgent: v.UserAgent,
			Timestamp: v.Timestamp,
		}
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	svg := render.TerminalSVG(render.Data{
		Theme:      theme,
		Uptime:     time.Since(h.startedAt),
		MemBytes:   ms.Alloc,
		TotalPings: total,
		Visitors:   entries,
	})

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(svg))
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "panic", rec, "path", r.URL.Path)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
