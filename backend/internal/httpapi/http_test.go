package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
)

const testOwnerID = "00000000-0000-4000-8000-000000000001"

type mock struct {
	loginCalls int
	logout     bool
}

func (m *mock) Login(context.Context, string, string) (access.Session, string, error) {
	m.loginCalls++
	return access.Session{OwnerID: testOwnerID, CSRF: "csrf", Expires: time.Now().Add(time.Hour)}, "testtoken", nil
}
func (m *mock) Current(_ context.Context, t string) (access.Session, error) {
	if t != "testtoken" {
		return access.Session{}, access.ErrDenied
	}
	return access.Session{OwnerID: testOwnerID, CSRF: "csrf"}, nil
}
func (m *mock) Inspect(ctx context.Context, token string) (access.Session, error) {
	return m.Current(ctx, token)
}
func (m *mock) Logout(context.Context, string) error { m.logout = true; return nil }

func registered(a *API) http.Handler {
	r := chi.NewRouter()
	a.Register(r)
	return r
}

func TestGuards(t *testing.T) {
	m := &mock{}
	a := New(m, "https://app.example.test")
	h := registered(a)
	for _, x := range []struct {
		method, path, origin, csrf string
		cookie                     bool
		want                       int
	}{
		{"POST", "/capture/previews", "", "", true, 403},
		{"POST", "/capture/previews", "https://evil.test", "csrf", true, 403},
		{"POST", "/capture/previews", a.Origin, "", true, 403},
		{"POST", "/capture/previews", a.Origin, "csrf", false, 401},
		{"POST", "/capture/previews", a.Origin, "csrf", true, 503},
		{"GET", "/catalog", "", "", false, 401},
		{"GET", "/catalog", "", "", true, 503},
		{"POST", "/auth/logout", a.Origin, "", false, 401},
		{"POST", "/auth/logout", a.Origin, "", true, 403},
		{"GET", "/auth/session", "", "", false, 401},
		{"GET", "/auth/session", "", "", true, 200},
	} {
		r := httptest.NewRequest(x.method, "/api/v1"+x.path, nil)
		r.Header.Set("Origin", x.origin)
		r.Header.Set("X-CSRF-Token", x.csrf)
		if x.cookie {
			r.AddCookie(&http.Cookie{Name: CookieName, Value: "testtoken"})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.want {
			t.Fatalf("%+v got %d", x, w.Code)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cache")
		}
		if x.want == 503 {
			var response api.Error
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Code != "PHASE_UNAVAILABLE" {
				t.Fatalf("phase response body = %s", w.Body.String())
			}
		}
	}
}
func TestLoginCookie(t *testing.T) {
	a := New(&mock{}, "https://app.example.test")
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"username":"owner","password":"password"}`))
	r.Header.Set("Origin", a.Origin)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	registered(a).ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	c := w.Result().Cookies()[0]
	if !c.Secure || !c.HttpOnly || c.Domain != "" || c.Path != "/" || c.SameSite != http.SameSiteStrictMode {
		t.Fatal(c)
	}
	if strings.Contains(w.Body.String(), "testtoken") {
		t.Fatal("token leaked")
	}
	var body api.Session
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.OwnerId.String() != testOwnerID || body.CsrfToken != "csrf" {
		t.Fatalf("unexpected session response: %s", w.Body.String())
	}
}

func TestPendingRoutesStayGated(t *testing.T) {
	a := New(&mock{}, "https://app.example.test")
	h := registered(a)
	param := regexp.MustCompile(`\{[^}]+\}`)
	for _, route := range PendingRoutes {
		t.Run(route.Method+route.Path, func(t *testing.T) {
			path := param.ReplaceAllString(route.Path, testOwnerID)
			req := httptest.NewRequest(route.Method, path, nil)
			req.Header.Set("Origin", a.Origin)
			req.Header.Set("X-CSRF-Token", "csrf")
			req.AddCookie(&http.Cookie{Name: CookieName, Value: "testtoken"})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			var body api.Error
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusServiceUnavailable || body.Code != api.PHASEUNAVAILABLE {
				t.Fatalf("got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestMalformedLogin(t *testing.T) {
	m := &mock{}
	a := New(m, "https://app.example.test")
	h := registered(a)
	for _, test := range []struct {
		name, mediaType, body string
		want                  int
		code                  api.ErrorCode
	}{
		{"unknown field", "application/json", `{"username":"owner","password":"x","admin":true}`, 400, api.INVALIDREQUEST},
		{"duplicate username", "application/json", `{"username":"owner","username":"owner","password":"x"}`, 400, api.INVALIDREQUEST},
		{"duplicate escaped key", "application/json", `{"username":"owner","password":"x","passwor\u0064":"x"}`, 400, api.INVALIDREQUEST},
		{"incorrect key case", "application/json", `{"Username":"owner","password":"x"}`, 400, api.INVALIDREQUEST},
		{"invalid UTF-8", "application/json", "{\"username\":\"\xff\",\"password\":\"x\"}", 400, api.INVALIDREQUEST},
		{"null body", "application/json", `null`, 400, api.INVALIDREQUEST},
		{"trailing JSON", "application/json", `{"username":"owner","password":"x"} {}`, 400, api.INVALIDREQUEST},
		{"missing username", "application/json", `{"password":"x"}`, 422, api.INVALIDREQUEST},
		{"oversized body", "application/json", `{"username":"owner","password":"` + strings.Repeat("x", 8192) + `"}`, 413, api.LIMITEXCEEDED},
		{"non JSON", "text/plain", `{"username":"owner","password":"x"}`, 415, api.INVALIDREQUEST},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(test.body))
			r.Header.Set("Origin", a.Origin)
			r.Header.Set("Content-Type", test.mediaType)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != test.want {
				t.Fatalf("got %d, want %d", w.Code, test.want)
			}
			var response api.Error
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Code != test.code || response.Retryable {
				t.Fatalf("unexpected error response: %s", w.Body.String())
			}
			if response.RequestId == "" || w.Header().Get("X-Request-ID") != response.RequestId {
				t.Fatal("missing or mismatched request ID")
			}
			if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Set-Cookie") != "" {
				t.Fatal("invalid login response must be noncacheable and must not set a cookie")
			}
		})
	}
	if m.loginCalls != 0 || len(a.attempts) != 0 {
		t.Fatal("malformed requests reached credential verification or consumed the login budget")
	}
}
func TestLogout(t *testing.T) {
	m := &mock{}
	a := New(m, "https://app.example.test")
	r := httptest.NewRequest("POST", "/api/v1/auth/logout", nil)
	r.Header.Set("Origin", a.Origin)
	r.Header.Set("X-CSRF-Token", "csrf")
	r.AddCookie(&http.Cookie{Name: CookieName, Value: "testtoken"})
	w := httptest.NewRecorder()
	registered(a).ServeHTTP(w, r)
	if w.Code != 204 || !m.logout || w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal(w.Code)
	}
}
