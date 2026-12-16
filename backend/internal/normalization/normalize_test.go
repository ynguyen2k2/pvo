package normalization

import (
	"errors"
	"strings"
	"testing"
)

func TestCanonicalReference(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"  take\t off  ", "take off"}, {"cafe\u0301", "café"},
		{"US", "US"}, {"us", "us"}, {"don’t", "don’t"}, {"don't", "don't"},
		{"A: Hi.\r\n B: Hello.", "A: Hi.\nB: Hello."},
		{"color", "color"}, {"colour", "colour"}, {"日本語", "日本語"},
		{"A\n\nB", "A\n\nB"},
		{"\n \t\n Xin cha\u0300o.\r\n\t", "Xin chào."},
		{"\u3000日本語\u00a0です。\u3000", "日本語 です。"},
		{"A\x1c\x1d\x1e\x1fB", "A B"},
		{"A\u2028B\u2029C", "A B C"},
		{"A\rB", "A\nB"}, {"a\u034fb", "a\u034fb"},
		{"  \nA\n \t \nB\n  ", "A\n\nB"},
		{"\u1100\u1161", "가"},
	}
	for _, c := range cases {
		t.Run(c.raw, func(t *testing.T) {
			got, err := Canonical(c.raw)
			if err != nil || got != c.want {
				t.Fatalf("got %q, %v; want %q", got, err, c.want)
			}
			again, err := Canonical(got)
			if err != nil || again != got {
				t.Fatalf("not idempotent: %q, %v", again, err)
			}
		})
	}
}
func TestInvalidText(t *testing.T) {
	for _, raw := range []string{"", " \n\t ", "a\x00b", string([]byte{255}), "\u3000", "\x1f"} {
		if _, err := Canonical(raw); !errors.Is(err, ErrInvalidText) {
			t.Fatalf("%q: %v", raw, err)
		}
	}
}
func TestStreamSafeGuard(t *testing.T) {
	if _, err := Canonical("a" + strings.Repeat("\u0301", 40)); !errors.Is(err, ErrStreamSafe) {
		t.Fatalf("expected explicit unsupported normalization: %v", err)
	}
}
