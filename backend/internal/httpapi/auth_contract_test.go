package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
)

type sessionLookupUnavailable struct{ mock }

func (sessionLookupUnavailable) Current(context.Context, string) (access.Session, error) {
	return access.Session{}, errors.New("private store diagnostic")
}

func TestSessionAndLogoutErrorContract(t *testing.T) {
	const origin = "https://app.example.test"
	healthy := &mock{}
	for _, tc := range []struct {
		name, method, path, origin, session, csrf string
		service                                   Service
		status                                    int
		code                                      api.ErrorCode
		retryable                                 bool
	}{
		{"missing session", "GET", "/auth/session", "", "", "", healthy, 401, api.UNAUTHENTICATED, false},
		{"stale session", "GET", "/auth/session", "", "stale", "", healthy, 401, api.UNAUTHENTICATED, false},
		{"foreign origin", "GET", "/auth/session", "https://other.example.test", "testtoken", "", healthy, 403, api.FORBIDDEN, false},
		{"session store failure", "GET", "/auth/session", "", "testtoken", "", &sessionLookupUnavailable{}, 503, api.UNAVAILABLE, true},
		{"stale CSRF", "POST", "/auth/logout", origin, "testtoken", "stale", healthy, 403, api.CSRFFAILED, false},
		{"stale cookie at logout", "POST", "/auth/logout", origin, "stale", "", healthy, 401, api.UNAUTHENTICATED, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/api/v1"+tc.path, nil)
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			if tc.session != "" {
				r.AddCookie(&http.Cookie{Name: CookieName, Value: tc.session})
			}
			if tc.csrf != "" {
				r.Header.Set("X-CSRF-Token", tc.csrf)
			}
			w := httptest.NewRecorder()
			registered(New(tc.service, origin)).ServeHTTP(w, r)

			var body api.Error
			decoder := json.NewDecoder(w.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&body); err != nil {
				t.Fatalf("invalid API error envelope: %v", err)
			}
			if w.Code != tc.status || body.Code != tc.code || body.Retryable != tc.retryable {
				t.Fatalf("got status %d, code %q, retryable %t", w.Code, body.Code, body.Retryable)
			}
			mediaType, _, err := mime.ParseMediaType(w.Header().Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				t.Fatalf("expected JSON media type, got %q", w.Header().Get("Content-Type"))
			}
			if body.RequestId == "" || body.RequestId != w.Header().Get("X-Request-ID") ||
				w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
				t.Fatal("unexpected cache, correlation, or cookie headers")
			}
			if body.Message == "" || strings.Contains(body.Message, "private store diagnostic") {
				t.Fatal("expected a public error message")
			}
		})
	}
	if healthy.logout {
		t.Fatal("a rejected logout reached the session service")
	}
}
