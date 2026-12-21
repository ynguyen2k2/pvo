package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/api"
)

const CookieName = "__Host-pvo_session"

type Service interface {
	Login(context.Context, string, string) (access.Session, string, error)
	Current(context.Context, string) (access.Session, error)
	Inspect(context.Context, string) (access.Session, error)
	Logout(context.Context, string) error
}
type API struct {
	Auth     Service
	Receipts ReceiptReader
	Origin   string
	Logger   *slog.Logger
	mu       sync.Mutex
	attempts []loginAttempt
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
func fail(w http.ResponseWriter, status int, code api.ErrorCode, msg string) {
	reply(w, status, api.Error{
		Code: code, Message: msg, RequestId: w.Header().Get("X-Request-ID"),
		Retryable: status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable,
	})
}

type requestIDKey struct{}

func (a *API) Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		id := requestID()
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if len(r.Header.Values("Origin")) > 1 || (origin != "" && origin != a.Origin) {
			fail(w, 403, api.FORBIDDEN, "Origin not allowed")
			return
		}
		if origin != "" && origin == a.Origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID, Retry-After")
			if r.Method == "OPTIONS" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, Idempotency-Key, X-Expected-Revision")
				w.WriteHeader(204)
				return
			}
		}
		if r.Method != "GET" && r.Method != "HEAD" && origin == "" {
			fail(w, 403, api.FORBIDDEN, "Origin required")
			return
		}
		ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), requestIDKey{}, id), 8*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

const (
	loginWindow      = time.Minute
	ownerLoginLimit  = 5
	sourceLoginLimit = 3
)

type loginAttempt struct {
	at   time.Time
	peer netip.Addr
}

func (a *API) admitLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.allowLogin(r.RemoteAddr, time.Now()) {
			w.Header().Set("Retry-After", strconv.Itoa(int(loginWindow/time.Second)))
			fail(w, http.StatusTooManyRequests, api.LIMITEXCEEDED, "Try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) allowLogin(remoteAddr string, now time.Time) bool {
	// Use the socket peer. Untrusted forwarding headers cannot define a bucket.
	// A malformed peer shares one fallback bucket.
	addr, _ := netip.ParseAddrPort(remoteAddr)
	peer := addr.Addr().Unmap().WithZone("")
	a.mu.Lock()
	defer a.mu.Unlock()
	keep := a.attempts[:0]
	fromPeer := 0
	for _, attempt := range a.attempts {
		if now.Sub(attempt.at) < loginWindow {
			keep = append(keep, attempt)
			if attempt.peer == peer {
				fromPeer++
			}
		}
	}
	a.attempts = keep
	// PVO has one owner. Every submitted username shares the account ceiling.
	if len(keep) >= ownerLoginLimit || fromPeer >= sourceLoginLimit {
		return false
	}
	a.attempts = append(keep, loginAttempt{at: now, peer: peer})
	return true
}
func sessionCookie(token string, expires time.Time) *http.Cookie {
	return &http.Cookie{Name: CookieName, Value: token, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, Expires: expires}
}
func validateLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			fail(w, 415, api.INVALIDREQUEST, "JSON required")
			return
		}
		body := http.MaxBytesReader(w, r.Body, 8192)
		defer body.Close()
		raw, err := io.ReadAll(body)
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			fail(w, 413, api.LIMITEXCEEDED, "Request too large")
			return
		}
		// Validate the whole body with strict JSON semantics before generated binding.
		var in *api.Login
		if err != nil || jsonv2.Unmarshal(raw, &in, jsonv2.RejectUnknownMembers(true)) != nil || in == nil {
			fail(w, 400, api.INVALIDREQUEST, "Invalid login input")
			return
		}
		usernameLength := utf8.RuneCountInString(in.Username)
		passwordLength := utf8.RuneCountInString(in.Password)
		if usernameLength < 1 || usernameLength > 128 || passwordLength < 1 || passwordLength > 1024 {
			fail(w, 422, api.INVALIDREQUEST, "Invalid login input")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		next.ServeHTTP(w, r)
	})
}
func (a *API) authorize(w http.ResponseWriter, r *http.Request, refresh bool) (access.Session, string, bool) {
	c, e := r.Cookie(CookieName)
	if e != nil {
		writeResponseError(w, r, authError(access.ErrDenied))
		return access.Session{}, "", false
	}
	unsafe := r.Method != http.MethodGet && r.Method != http.MethodHead
	check := a.Auth.Inspect
	if refresh && !unsafe {
		check = a.Auth.Current
	}
	s, e := check(r.Context(), c.Value)
	if e != nil {
		writeResponseError(w, r, authError(e))
		return access.Session{}, "", false
	}
	if unsafe {
		csrf := r.Header.Values("X-CSRF-Token")
		if len(csrf) != 1 || csrf[0] == "" || !hmac.Equal([]byte(csrf[0]), []byte(s.CSRF)) {
			fail(w, 403, api.CSRFFAILED, "CSRF validation failed")
			return access.Session{}, "", false
		}
	}
	return s, c.Value, true
}
func (a *API) Pending(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := a.authorize(w, r, false); ok {
		fail(w, 503, api.PHASEUNAVAILABLE, "Not implemented in this milestone")
	}
}
func (a *API) NotFound(w http.ResponseWriter, r *http.Request) {
	fail(w, 404, api.NOTFOUND, "Resource unavailable")
}
func ValidOrigin(s string) bool {
	return strings.HasPrefix(s, "https://") || s == "http://localhost:5173" || s == "http://127.0.0.1:5173"
}
