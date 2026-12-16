package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"pvo.local/backend/internal/access"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const CookieName = "__Host-pvo_session"

type Service interface {
	Login(context.Context, string, string) (access.Session, string, error)
	Current(context.Context, string) (access.Session, error)
	Logout(context.Context, string) error
}
type API struct {
	Auth     Service
	Origin   string
	mu       sync.Mutex
	attempts []time.Time
	busy     chan struct{}
}

func New(s Service, origin string) *API {
	return &API{Auth: s, Origin: origin, busy: make(chan struct{}, 1)}
}
func requestID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "unavailable"
	}
	return hex.EncodeToString(b)
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code, msg string) {
	reply(w, status, map[string]any{"code": code, "message": msg, "requestId": w.Header().Get("X-Request-ID"), "retryable": status == 429 || status == 503})
}
func (a *API) Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Request-ID", requestID())
		w.Header().Set("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin != "" && origin != a.Origin {
			fail(w, 403, "FORBIDDEN", "Origin not allowed")
			return
		}
		if origin == a.Origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
			if r.Method == "OPTIONS" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, Idempotency-Key, X-Expected-Revision")
				w.WriteHeader(204)
				return
			}
		}
		if r.Method != "GET" && r.Method != "HEAD" && origin != a.Origin {
			fail(w, 403, "FORBIDDEN", "Origin required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func (a *API) allowLogin() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	keep := a.attempts[:0]
	for _, t := range a.attempts {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	a.attempts = keep
	if len(keep) >= 5 {
		return false
	}
	a.attempts = append(a.attempts, now)
	return true
}
func sessionCookie(token string, expires time.Time) *http.Cookie {
	return &http.Cookie{Name: CookieName, Value: token, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, Expires: expires}
}
func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	mt, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || mt != "application/json" {
		fail(w, 415, "INVALID_REQUEST", "JSON required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if e = d.Decode(&in); e != nil {
		var large *http.MaxBytesError
		if errors.As(e, &large) {
			fail(w, 413, "LIMIT_EXCEEDED", "Request too large")
			return
		}
		fail(w, 400, "INVALID_REQUEST", "Invalid login input")
		return
	}
	if e = d.Decode(new(any)); e != io.EOF {
		fail(w, 400, "INVALID_REQUEST", "Invalid login input")
		return
	}
	if utf8.RuneCountInString(in.Username) < 1 || utf8.RuneCountInString(in.Username) > 128 || utf8.RuneCountInString(in.Password) < 1 || utf8.RuneCountInString(in.Password) > 1024 {
		fail(w, 422, "INVALID_REQUEST", "Invalid login input")
		return
	}
	if !a.allowLogin() {
		fail(w, 429, "LIMIT_EXCEEDED", "Try again later")
		return
	}
	select {
	case a.busy <- struct{}{}:
		defer func() { <-a.busy }()
	default:
		fail(w, 429, "BUSY", "Try again later")
		return
	}
	s, t, e := a.Auth.Login(r.Context(), in.Username, in.Password)
	if e != nil {
		authError(w, e)
		return
	}
	http.SetCookie(w, sessionCookie(t, s.Expires))
	reply(w, 200, s)
}
func authError(w http.ResponseWriter, e error) {
	if errors.Is(e, access.ErrDenied) {
		fail(w, 401, "UNAUTHENTICATED", "Authentication required")
	} else {
		fail(w, 503, "UNAVAILABLE", "Access temporarily unavailable")
	}
}
func (a *API) authorize(w http.ResponseWriter, r *http.Request) (access.Session, string, bool) {
	c, e := r.Cookie(CookieName)
	if e != nil {
		authError(w, access.ErrDenied)
		return access.Session{}, "", false
	}
	s, e := a.Auth.Current(r.Context(), c.Value)
	if e != nil {
		authError(w, e)
		return access.Session{}, "", false
	}
	if r.Method != "GET" && r.Method != "HEAD" && !hmac.Equal([]byte(r.Header.Get("X-CSRF-Token")), []byte(s.CSRF)) {
		fail(w, 403, "CSRF_FAILED", "CSRF validation failed")
		return access.Session{}, "", false
	}
	return s, c.Value, true
}
func (a *API) Session(w http.ResponseWriter, r *http.Request) {
	s, _, ok := a.authorize(w, r)
	if ok {
		reply(w, 200, s)
	}
}
func (a *API) Logout(w http.ResponseWriter, r *http.Request) {
	_, tok, ok := a.authorize(w, r)
	if !ok {
		return
	}
	if e := a.Auth.Logout(r.Context(), tok); e != nil {
		authError(w, e)
		return
	}
	c := sessionCookie("", time.Unix(1, 0))
	c.MaxAge = -1
	http.SetCookie(w, c)
	w.WriteHeader(204)
}
func (a *API) Pending(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := a.authorize(w, r); ok {
		fail(w, 503, "PHASE_UNAVAILABLE", "Not implemented in this milestone")
	}
}
func (a *API) NotFound(w http.ResponseWriter, r *http.Request) {
	fail(w, 404, "NOT_FOUND", "Resource unavailable")
}
func ValidOrigin(s string) bool {
	return strings.HasPrefix(s, "https://") || s == "http://localhost:5173" || s == "http://127.0.0.1:5173"
}
