package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
	"pvo.local/backend/internal/operations"
)

const (
	contractOrigin    = "https://app.example.test"
	privateDiagnostic = "private store diagnostic"
)

type sessionLookupUnavailable struct{ mock }

func (sessionLookupUnavailable) Current(context.Context, string) (access.Session, error) {
	return access.Session{}, errors.New(privateDiagnostic)
}

type logoutUnavailable struct{ mock }

func (logoutUnavailable) Logout(context.Context, string) error {
	return errors.New(privateDiagnostic)
}

// contractError checks the wire response shared by the four live endpoints.
func contractError(t *testing.T, w *httptest.ResponseRecorder, status int, code api.ErrorCode, retryable bool) {
	t.Helper()
	decoder := json.NewDecoder(w.Body)
	decoder.DisallowUnknownFields()
	var body api.Error
	if err := decoder.Decode(&body); err != nil {
		t.Fatalf("invalid API error envelope: %v", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		t.Fatal("expected exactly one JSON error envelope")
	}
	if w.Code != status || body.Code != code || body.Retryable != retryable {
		t.Fatalf("got status %d, code %q, retryable %t; want %d, %q, %t",
			w.Code, body.Code, body.Retryable, status, code, retryable)
	}
	mediaType, _, err := mime.ParseMediaType(w.Header().Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		t.Fatalf("expected JSON media type, got %q", w.Header().Get("Content-Type"))
	}
	if body.RequestId == "" || body.RequestId != w.Header().Get("X-Request-ID") ||
		w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
		t.Fatal("unexpected cache, correlation, or cookie headers")
	}
	if body.Message == "" || strings.Contains(body.Message, privateDiagnostic) {
		t.Fatal("expected a public error message")
	}
}

type rejectedLogin struct {
	mock
	err error
}

func (m *rejectedLogin) Login(context.Context, string, string) (access.Session, string, error) {
	m.loginCalls++
	return access.Session{}, "", m.err
}

func TestLoginErrorContract(t *testing.T) {
	const login = `{"username":"owner","password":"synthetic"}`
	for _, tc := range []struct {
		name, origin string
		loginError   error
		busy         bool
		budgetFull   bool
		status       int
		code         api.ErrorCode
		retryable    bool
		calls        int
	}{
		{"missing origin", "", nil, false, false, 403, api.FORBIDDEN, false, 0},
		{"foreign origin", "https://other.example.test", nil, false, false, 403, api.FORBIDDEN, false, 0},
		{"denied credentials", contractOrigin, access.ErrDenied, false, false, 401, api.UNAUTHENTICATED, false, 1},
		{"store failure", contractOrigin, errors.New(privateDiagnostic), false, false, 503, api.UNAVAILABLE, true, 1},
		{"verifier busy", contractOrigin, nil, true, false, 429, api.BUSY, true, 0},
		{"rate limited", contractOrigin, nil, false, true, 429, api.LIMITEXCEEDED, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &rejectedLogin{err: tc.loginError}
			a := New(service, contractOrigin)
			if tc.busy {
				a.busy <- struct{}{}
			}
			if tc.budgetFull {
				now := time.Now()
				a.attempts = make([]loginAttempt, ownerLoginLimit)
				for i := range a.attempts {
					a.attempts[i].at = now
				}
			}
			r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(login))
			r.Header.Set("Content-Type", "application/json")
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			registered(a).ServeHTTP(w, r)
			contractError(t, w, tc.status, tc.code, tc.retryable)
			if service.loginCalls != tc.calls {
				t.Fatalf("credential verifier called %d times, want %d", service.loginCalls, tc.calls)
			}
			if tc.origin != contractOrigin && (len(a.attempts) != 0 || w.Header().Get("Access-Control-Allow-Origin") != "") {
				t.Fatal("blocked origin reached admission or received CORS access")
			}
		})
	}
}

func TestSessionAndLogoutErrorContract(t *testing.T) {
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
		{"missing CSRF", "POST", "/auth/logout", contractOrigin, "testtoken", "", healthy, 403, api.CSRFFAILED, false},
		{"stale CSRF", "POST", "/auth/logout", contractOrigin, "testtoken", "stale", healthy, 403, api.CSRFFAILED, false},
		{"stale cookie at logout", "POST", "/auth/logout", contractOrigin, "stale", "", healthy, 401, api.UNAUTHENTICATED, false},
		{"logout store failure", "POST", "/auth/logout", contractOrigin, "testtoken", "csrf", &logoutUnavailable{}, 503, api.UNAVAILABLE, true},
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
			registered(New(tc.service, contractOrigin)).ServeHTTP(w, r)
			contractError(t, w, tc.status, tc.code, tc.retryable)
		})
	}
	if healthy.logout {
		t.Fatal("a rejected logout reached the session service")
	}
}

type receiptContractAccess struct {
	mock
	token string
}

func (s receiptContractAccess) Current(_ context.Context, token string) (access.Session, error) {
	if token != s.token {
		return access.Session{}, access.ErrDenied
	}
	return access.Session{OwnerID: testOwnerID, CSRF: "csrf"}, nil
}

type receiptContractReader func(context.Context, string, [32]byte, string) (*operations.ReceiptView, error)

func (f receiptContractReader) ReadReceipt(ctx context.Context, owner string, hash [32]byte, key string) (*operations.ReceiptView, error) {
	return f(ctx, owner, hash, key)
}

func TestReceiptLookupContract(t *testing.T) {
	const key = "20261218T100000Z_00000000000000000000000000000000"
	token := strings.Repeat("A", 43)
	tokenHash, err := access.TokenHash(token)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, key, token, origin string
		withoutReader            bool
		readerError              error
		status                   int
		code                     api.ErrorCode
		retryable                bool
		calls                    int
	}{
		{"missing session", "bad-key", "", "", false, nil, 401, api.UNAUTHENTICATED, false, 0},
		{"foreign origin", key, token, "https://other.example.test", false, nil, 403, api.FORBIDDEN, false, 0},
		{"invalid key", "bad-key", token, contractOrigin, false, nil, 400, api.INVALIDREQUEST, false, 0},
		{"unavailable reader", key, token, contractOrigin, true, nil, 503, api.UNAVAILABLE, true, 0},
		{"session revoked during lookup", key, token, contractOrigin, false, access.ErrDenied, 401, api.UNAUTHENTICATED, false, 1},
		{"receipt store failure", key, token, contractOrigin, false, errors.New(privateDiagnostic), 503, api.UNAVAILABLE, true, 1},
		{"unknown receipt", key, token, contractOrigin, false, nil, 200, "", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := New(&receiptContractAccess{token: token}, contractOrigin)
			calls := 0
			if !tc.withoutReader {
				a.Receipts = receiptContractReader(func(_ context.Context, owner string, hash [32]byte, lookupKey string) (*operations.ReceiptView, error) {
					calls++
					if owner != testOwnerID || hash != tokenHash || lookupKey != key {
						t.Fatal("lookup did not forward the authorized owner, hashed token, and exact key")
					}
					return nil, tc.readerError
				})
			}
			r := httptest.NewRequest(http.MethodGet, "/api/v1/receipts/"+tc.key, nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: CookieName, Value: tc.token})
			}
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			registered(a).ServeHTTP(w, r)
			if calls != tc.calls {
				t.Fatalf("receipt reader called %d times, want %d", calls, tc.calls)
			}
			if tc.status != http.StatusOK {
				contractError(t, w, tc.status, tc.code, tc.retryable)
				return
			}
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil ||
				w.Code != http.StatusOK || len(body) != 2 || body["key"] != key ||
				body["state"] != string(api.UnknownOrExpired) {
				t.Fatalf("unexpected unknown receipt: status %d, body %s", w.Code, w.Body.String())
			}
			if w.Header().Get("X-Request-ID") == "" || w.Header().Get("Cache-Control") != "no-store" ||
				w.Header().Get("Set-Cookie") != "" {
				t.Fatal("unexpected cache, correlation, or cookie headers")
			}
		})
	}
}

func TestLoginThrottlesOwnerAndNetworkPeer(t *testing.T) {
	service := &rejectedLogin{err: access.ErrDenied}
	a := New(service, contractOrigin)
	router := registered(a)
	for _, tc := range []struct {
		peer, forwarded string
		status          int
		code            api.ErrorCode
	}{
		{"192.0.2.20:2401", "203.0.113.1", 401, api.UNAUTHENTICATED},
		{"192.0.2.20:2402", "203.0.113.2", 401, api.UNAUTHENTICATED},
		{"[::ffff:192.0.2.20]:2403", "203.0.113.3", 401, api.UNAUTHENTICATED},
		{"192.0.2.20:2404", "203.0.113.4", 429, api.LIMITEXCEEDED},
		{"192.0.2.21:2401", "203.0.113.1", 401, api.UNAUTHENTICATED},
		{"[2001:db8::1]:2401", "", 401, api.UNAUTHENTICATED},
		{"192.0.2.22:2401", "", 429, api.LIMITEXCEEDED},
	} {
		r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("{\"username\":\"synthetic\",\"password\":\"synthetic\"}"))
		r.RemoteAddr = tc.peer
		r.Header.Set("Origin", contractOrigin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Forwarded-For", tc.forwarded)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		contractError(t, w, tc.status, tc.code, tc.status == 429)
		if tc.status == 429 && (w.Header().Get("Retry-After") != "60" ||
			!strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "Retry-After")) {
			t.Fatal("throttled login lacked a usable retry delay")
		}
	}
	if service.loginCalls != ownerLoginLimit || len(a.attempts) != ownerLoginLimit {
		t.Fatal("limited attempts reached the verifier or accumulated in the budget")
	}

	last := a.attempts[len(a.attempts)-1].at
	if !a.allowLogin("192.0.2.20:2450", last.Add(loginWindow)) || len(a.attempts) != 1 {
		t.Fatal("elapsed throttle window did not release the old attempts")
	}
}
