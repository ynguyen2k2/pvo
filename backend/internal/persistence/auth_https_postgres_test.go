package persistence

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
	"pvo.local/backend/internal/httpapi"
)

func checkHTTPSessionPolicy(t *testing.T, ctx context.Context, service access.Service, username, password string) {
	t.Helper()
	const origin = "https://pvo-fixture.example.test"
	started := time.Now().UTC().Truncate(time.Microsecond)
	var clock atomic.Int64
	clock.Store(started.UnixMicro())
	service.Now = func() time.Time { return time.UnixMicro(clock.Load()).UTC() }

	r := chi.NewRouter()
	httpapi.New(service, origin).Register(r)
	server := httptest.NewTLSServer(r)
	defer server.Close()
	client := server.Client()

	request := func(method, path string, origins, csrf []string, input []byte, cookie *http.Cookie, status int, code api.ErrorCode) (http.Header, []byte) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, server.URL+"/api/v1"+path, bytes.NewReader(input))
		if err != nil {
			t.Fatal("could not create HTTPS fixture request")
		}
		for _, value := range origins {
			req.Header.Add("Origin", value)
		}
		for _, value := range csrf {
			req.Header.Add("X-CSRF-Token", value)
		}
		if input != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal("HTTPS fixture request failed")
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.TLS == nil || res.StatusCode != status {
			t.Fatalf("%s %s: got status %d, want %d", method, path, res.StatusCode, status)
		}
		if res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Request-ID") == "" {
			t.Fatal("missing cache or correlation header")
		}
		if status >= 400 {
			var failure api.Error
			if err := json.Unmarshal(body, &failure); err != nil || failure.Code != code || failure.Retryable != (status == 503) ||
				failure.RequestId != res.Header.Get("X-Request-ID") || res.Header.Get("Set-Cookie") != "" {
				t.Fatalf("%s %s: incorrect error envelope or cookie", method, path)
			}
		}
		return res.Header, body
	}

	trusted := []string{origin}
	payload, err := json.Marshal(api.Login{Username: username, Password: password})
	if err != nil {
		t.Fatal("could not encode login fixture")
	}
	headers, _ := request("POST", "/auth/login", []string{origin, "https://foreign.example.test"}, nil, payload, nil, 403, api.FORBIDDEN)
	if headers.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("ambiguous origin received CORS access")
	}

	login := func() (*http.Cookie, api.Session) {
		t.Helper()
		headers, body := request("POST", "/auth/login", trusted, nil, payload, nil, 200, "")
		cookies := (&http.Response{Header: headers}).Cookies()
		var session api.Session
		if err := json.Unmarshal(body, &session); err != nil || session.CsrfToken == "" ||
			!session.ExpiresAt.Equal(started.Add(7*24*time.Hour)) || !session.IdleExpiresAt.Equal(started.Add(24*time.Hour)) {
			t.Fatal("unexpected login session response")
		}
		if len(cookies) != 1 || cookies[0].Name != httpapi.CookieName || !cookies[0].Secure || !cookies[0].HttpOnly ||
			cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Path != "/" || cookies[0].Domain != "" ||
			!cookies[0].Expires.Equal(session.ExpiresAt.Truncate(time.Second)) ||
			headers.Get("Access-Control-Allow-Origin") != origin || headers.Get("Access-Control-Allow-Credentials") != "true" {
			t.Fatal("unexpected login cookie or CORS policy")
		}
		return cookies[0], session
	}

	idleCookie, idleSession := login()
	absoluteCookie, _ := login()
	logoutCookie, logoutSession := login()
	request("GET", "/auth/session", trusted, nil, nil,
		&http.Cookie{Name: httpapi.CookieName, Value: "malformed"}, 401, api.UNAUTHENTICATED)
	request("POST", "/auth/logout", trusted, []string{logoutSession.CsrfToken, "invalid"}, nil, logoutCookie, 403, api.CSRFFAILED)
	request("GET", "/auth/session", trusted, nil, nil, logoutCookie, 200, "")
	headers, _ = request("POST", "/auth/logout", trusted, []string{logoutSession.CsrfToken}, nil, logoutCookie, 204, "")
	cookies := (&http.Response{Header: headers}).Cookies()
	if len(cookies) != 1 || cookies[0].Name != httpapi.CookieName || cookies[0].Value != "" || cookies[0].MaxAge >= 0 {
		t.Fatal("logout did not clear the session cookie")
	}
	request("GET", "/auth/session", trusted, nil, nil, logoutCookie, 401, api.UNAUTHENTICATED)

	touch := func(cookie *http.Cookie, elapsed time.Duration, expectedIdle time.Time) {
		t.Helper()
		clock.Store(started.Add(elapsed).UnixMicro())
		_, body := request("GET", "/auth/session", trusted, nil, nil, cookie, 200, "")
		var session api.Session
		if err := json.Unmarshal(body, &session); err != nil || !session.IdleExpiresAt.Equal(expectedIdle) ||
			!session.ExpiresAt.Equal(started.Add(7*24*time.Hour)) {
			t.Fatal("unexpected persisted session deadline")
		}
	}

	// Keep one session active while a different session crosses its idle deadline.
	touch(absoluteCookie, 23*time.Hour, started.Add(47*time.Hour))
	touch(idleCookie, 23*time.Hour, started.Add(47*time.Hour))
	touch(absoluteCookie, 46*time.Hour, started.Add(70*time.Hour))
	request("POST", "/auth/logout", trusted, []string{"synthetic-invalid"}, nil, idleCookie, 403, api.CSRFFAILED)
	request("GET", "/catalog", trusted, nil, nil, idleCookie, 503, api.PHASEUNAVAILABLE)
	request("POST", "/capture/commits", trusted, []string{idleSession.CsrfToken}, nil, idleCookie, 503, api.PHASEUNAVAILABLE)
	wrongKey := service
	wrongKey.Key = bytes.Clone(service.Key)
	wrongKey.Key[0] ^= 1
	if _, err := wrongKey.Current(ctx, idleCookie.Value); !errors.Is(err, access.ErrDenied) {
		t.Fatal("a mismatched session verifier was accepted")
	}

	clock.Store(started.Add(47 * time.Hour).UnixMicro())
	request("GET", "/auth/session", trusted, nil, nil, idleCookie, 401, api.UNAUTHENTICATED)
	for step := 3; step <= 7; step++ {
		elapsed := time.Duration(step) * 23 * time.Hour
		deadline := min(elapsed+24*time.Hour, 7*24*time.Hour)
		touch(absoluteCookie, elapsed, started.Add(deadline))
	}
	clock.Store(started.Add(7 * 24 * time.Hour).UnixMicro())
	request("GET", "/auth/session", trusted, nil, nil, absoluteCookie, 401, api.UNAUTHENTICATED)
	t.Log("HTTPS verified strict cookies, CORS and CSRF rejection, logout revocation, rejected requests without idle refresh, and both expiry deadlines.")
}
