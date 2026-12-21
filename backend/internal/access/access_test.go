package access

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fake struct {
	r       Record
	revoked bool
	version int64
}

func (f *fake) Account(_ context.Context, u string) (Account, error) {
	if u != "owner" {
		return Account{}, ErrDenied
	}
	return Account{"id", "hash", f.version}, nil
}
func (f *fake) Create(_ context.Context, r Record) error { f.r = r; return nil }
func (f *fake) ReadSession(_ context.Context, token, verifier [32]byte, now time.Time) (Record, error) {
	if f.revoked || token != f.r.TokenHash || verifier != f.r.CSRFHash || f.r.Version != f.version ||
		!now.Before(f.r.Expires) || !now.Before(f.r.LastSeen.Add(24*time.Hour)) {
		return Record{}, ErrDenied
	}
	return f.r, nil
}

func (f *fake) TouchSession(ctx context.Context, token, verifier [32]byte, now time.Time) (Record, error) {
	if _, err := f.ReadSession(ctx, token, verifier, now); err != nil {
		return Record{}, err
	}
	if now.After(f.r.LastSeen) {
		f.r.LastSeen = now
	}
	return f.r, nil
}

func (f *fake) Revoke(_ context.Context, h [32]byte, _ time.Time) error {
	if h != f.r.TokenHash {
		return ErrDenied
	}
	f.revoked = true
	return nil
}
func fixture() (*fake, Service, *time.Time) {
	f := &fake{version: 1}
	n := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	s := Service{Store: f, Key: make([]byte, 32), DummyHash: "dummy", Verify: func(h, p string) bool { return h == "hash" && p == "correct" }, Now: func() time.Time { return n }}
	return f, s, &n
}
func TestLoginAndLogout(t *testing.T) {
	f, s, _ := fixture()
	ctx := context.Background()
	if _, _, e := s.Login(ctx, "owner", "wrong"); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	v, tok, e := s.Login(ctx, "owner", "correct")
	if e != nil || v.CSRF == tok || len(tok) != 43 {
		t.Fatal("login", e)
	}
	if x, e := s.Current(ctx, tok); e != nil || x.CSRF != v.CSRF {
		t.Fatal("current", e)
	}
	if e = s.Logout(ctx, tok); e != nil || !f.revoked {
		t.Fatal(e)
	}
	if _, e = s.Current(ctx, tok); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
}
func TestIdleAndCredentialVersion(t *testing.T) {
	f, s, n := fixture()
	ctx := context.Background()
	_, tok, _ := s.Login(ctx, "owner", "correct")
	*n = n.Add(24 * time.Hour)
	if _, e := s.Current(ctx, tok); !errors.Is(e, ErrDenied) {
		t.Fatal("idle", e)
	}
	_, tok, _ = s.Login(ctx, "owner", "correct")
	f.version++
	if _, e := s.Current(ctx, tok); !errors.Is(e, ErrDenied) {
		t.Fatal("version", e)
	}
}
func TestTokenFormat(t *testing.T) {
	for _, v := range []string{"", "abc", "bad+token", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="} {
		if _, e := TokenHash(v); e == nil {
			t.Fatal(v)
		}
	}
}
func TestAbsoluteExpiry(t *testing.T) {
	_, s, n := fixture()
	ctx := context.Background()
	_, tok, _ := s.Login(ctx, "owner", "correct")
	for i := 0; i < 13; i++ {
		*n = n.Add(12 * time.Hour)
		if _, e := s.Current(ctx, tok); e != nil {
			t.Fatal(e)
		}
	}
	*n = n.Add(12 * time.Hour)
	if _, e := s.Current(ctx, tok); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
}
