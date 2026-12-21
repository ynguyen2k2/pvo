package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (a *API) logRequests(next http.Handler) http.Handler {
	if a.Logger == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		response := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(response, r)
		status := response.Status()
		if status == 0 {
			status = http.StatusOK
		}
		// A registered template omits parameters. Raw URLs, headers and errors
		// can contain credentials or linguistic content.
		route := "unmatched"
		if ctx := chi.RouteContext(r.Context()); ctx != nil {
			if pattern := ctx.RoutePattern(); pattern != "" {
				route = pattern
			}
		}
		a.Logger.InfoContext(r.Context(), "http request",
			"request_id", response.Header().Get("X-Request-ID"), "route", route,
			"status", status, "duration_ms", time.Since(start).Milliseconds())
	})
}
