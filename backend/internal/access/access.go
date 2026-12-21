// Package access implements session policy independently of transport and SQL.
package access

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"
)

var ErrDenied = errors.New("access denied")

type Account struct {
	ID, PasswordHash string
	Version          int64
}
type Record struct {
	OwnerID                   string
	Version                   int64
	TokenHash, CSRFHash       [32]byte
	Issued, Expires, LastSeen time.Time
}
type Store interface {
	Account(context.Context, string) (Account, error)
	Create(context.Context, Record) error
	ReadSession(context.Context, [32]byte, [32]byte, time.Time) (Record, error)
	TouchSession(context.Context, [32]byte, [32]byte, time.Time) (Record, error)
	Revoke(context.Context, [32]byte, time.Time) error
}
type Session struct {
	OwnerID     string    `json:"ownerId"`
	CSRF        string    `json:"csrfToken"`
	Expires     time.Time `json:"expiresAt"`
	IdleExpires time.Time `json:"idleExpiresAt"`
}
type Service struct {
	Store     Store
	Verify    func(string, string) bool
	DummyHash string
	Key       []byte
	Now       func() time.Time
}

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func TokenHash(token string) ([32]byte, error) {
	b, e := base64.RawURLEncoding.Strict().DecodeString(token)
	if e != nil || len(b) != 32 || base64.RawURLEncoding.EncodeToString(b) != token {
		return [32]byte{}, ErrDenied
	}
	return sha256.Sum256([]byte(token)), nil
}
func (s Service) csrf(token string) string {
	h := hmac.New(sha256.New, s.Key)
	h.Write([]byte("pvo-csrf-v1\x00" + token))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
func (s Service) view(r Record, token string) Session {
	idle := r.LastSeen.Add(24 * time.Hour)
	if idle.After(r.Expires) {
		idle = r.Expires
	}
	return Session{r.OwnerID, s.csrf(token), r.Expires, idle}
}
func (s Service) Login(ctx context.Context, user, password string) (Session, string, error) {
	a, e := s.Store.Account(ctx, user)
	if e != nil && !errors.Is(e, ErrDenied) {
		return Session{}, "", e
	}
	if errors.Is(e, ErrDenied) {
		s.Verify(s.DummyHash, password)
		return Session{}, "", ErrDenied
	}
	if !s.Verify(a.PasswordHash, password) {
		return Session{}, "", ErrDenied
	}
	token, e := randomToken()
	if e != nil {
		return Session{}, "", e
	}
	hash, _ := TokenHash(token)
	now := s.now()
	r := Record{a.ID, a.Version, hash, sha256.Sum256([]byte(s.csrf(token))), now, now.Add(7 * 24 * time.Hour), now}
	if e = s.Store.Create(ctx, r); e != nil {
		return Session{}, "", e
	}
	return s.view(r, token), token, nil
}
func (s Service) Current(ctx context.Context, token string) (Session, error) {
	return s.checkSession(ctx, token, true)
}

// Inspect authenticates a session without treating the request as activity.
func (s Service) Inspect(ctx context.Context, token string) (Session, error) {
	return s.checkSession(ctx, token, false)
}

func (s Service) checkSession(ctx context.Context, token string, refresh bool) (Session, error) {
	hash, err := TokenHash(token)
	if err != nil {
		return Session{}, err
	}
	verifier := sha256.Sum256([]byte(s.csrf(token)))
	check := s.Store.ReadSession
	if refresh {
		check = s.Store.TouchSession
	}
	record, err := check(ctx, hash, verifier, s.now())
	if err != nil {
		return Session{}, err
	}
	if !hmac.Equal(verifier[:], record.CSRFHash[:]) {
		return Session{}, ErrDenied
	}
	return s.view(record, token), nil
}

func (s Service) Logout(ctx context.Context, token string) error {
	hash, e := TokenHash(token)
	if e != nil {
		return e
	}
	return s.Store.Revoke(ctx, hash, s.now())
}
