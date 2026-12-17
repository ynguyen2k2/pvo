package operations

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func key(t time.Time) string { return t.Format(KeyLayout) + "_" + strings.Repeat("a", 32) }
func TestAdmission(t *testing.T) {
	n := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	epoch := n.Add(-time.Hour)
	for _, x := range []struct {
		delta time.Duration
		ok    bool
	}{{-15 * time.Minute, true}, {-15*time.Minute - time.Second, false}, {2 * time.Minute, true}, {2*time.Minute + time.Second, false}, {0, true}} {
		e := AdmitNew(key(n.Add(x.delta)), n, epoch)
		if (e == nil) != x.ok {
			t.Fatal(x, e)
		}
	}
	if e := AdmitNew(key(n.Add(-time.Second)), n, n); !errors.Is(e, ErrWindow) {
		t.Fatal(e)
	}
	for _, k := range []string{"bad", strings.ToUpper(key(n)), "20260230T100000Z_" + strings.Repeat("a", 32)} {
		if _, e := KeyTime(k); e == nil {
			t.Fatal(k)
		}
	}
}
func TestVerifier(t *testing.T) {
	k := make([]byte, 32)
	a, e := Verifier(k, "owner", "epoch", "POST", "/items", []byte(`{"a":1}`))
	if e != nil {
		t.Fatal(e)
	}
	b, _ := Verifier(k, "owner", "epoch", "POST", "/items", []byte(`{"a":1}`))
	if a != b {
		t.Fatal("not stable")
	}
	for _, v := range []struct{ o, e, m, p, b string }{{"other", "epoch", "POST", "/items", `{"a":1}`}, {"owner", "new", "POST", "/items", `{"a":1}`}, {"owner", "epoch", "PUT", "/items", `{"a":1}`}, {"owner", "epoch", "POST", "/other", `{"a":1}`}, {"owner", "epoch", "POST", "/items", `{"a":2}`}} {
		x, _ := Verifier(k, v.o, v.e, v.m, v.p, []byte(v.b))
		if x == a {
			t.Fatal(v)
		}
	}
}
