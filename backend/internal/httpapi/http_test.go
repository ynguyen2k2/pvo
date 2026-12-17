package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"pvo.local/backend/internal/access"
	"strings"
	"testing"
	"time"
)

type mock struct{ logout bool }

func (m *mock) Login(context.Context, string, string) (access.Session, string, error) {
	return access.Session{OwnerID: "id", CSRF: "csrf", Expires: time.Now().Add(time.Hour)}, "testtoken", nil
}
func (m *mock) Current(_ context.Context, t string) (access.Session, error) {
	if t != "testtoken" {
		return access.Session{}, access.ErrDenied
	}
	return access.Session{OwnerID: "id", CSRF: "csrf"}, nil
}
func (m *mock) Logout(context.Context, string) error { m.logout = true; return nil }
func TestGuards(t *testing.T) {
	m := &mock{}
	a := New(m, "https://app.example.test")
	h := a.Headers(http.HandlerFunc(a.Pending))
	for _, x := range []struct {
		method, origin, csrf string
		cookie               bool
		want                 int
	}{{"POST", "", "", true, 403}, {"POST", "https://evil.test", "csrf", true, 403}, {"POST", a.Origin, "", true, 403}, {"POST", a.Origin, "csrf", false, 401}, {"POST", a.Origin, "csrf", true, 503}, {"GET", "", "", false, 401}, {"GET", "", "", true, 503}} {
		r := httptest.NewRequest(x.method, "/x", nil)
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
	}
}
func TestLoginCookie(t *testing.T) {
	a := New(&mock{}, "https://app.example.test")
	r := httptest.NewRequest("POST", "/auth/login", strings.NewReader(`{"username":"owner","password":"password"}`))
	r.Header.Set("Origin", a.Origin)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.Headers(http.HandlerFunc(a.Login)).ServeHTTP(w, r)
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
}
func TestMalformedLogin(t *testing.T) {
	a := New(&mock{}, "https://app.example.test")
	for _, body := range []string{`{"username":"owner","password":"x","admin":true}`, `{"username":"owner","password":"x"} {}`} {
		r := httptest.NewRequest("POST", "/auth/login", strings.NewReader(body))
		r.Header.Set("Origin", a.Origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.Headers(http.HandlerFunc(a.Login)).ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
}
func TestLogout(t *testing.T) {
	m := &mock{}
	a := New(m, "https://app.example.test")
	r := httptest.NewRequest("POST", "/auth/logout", nil)
	r.Header.Set("Origin", a.Origin)
	r.Header.Set("X-CSRF-Token", "csrf")
	r.AddCookie(&http.Cookie{Name: CookieName, Value: "testtoken"})
	w := httptest.NewRecorder()
	a.Headers(http.HandlerFunc(a.Logout)).ServeHTTP(w, r)
	if w.Code != 204 || !m.logout || w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal(w.Code)
	}
}
