// Package operations contains pure admission and request-verifier primitives.
// Durable receipt lookup must precede admission inside the domain transaction.
package operations

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"hash"
	"strings"
	"time"
)

const KeyLayout = "20060102T150405Z"

var ErrKey = errors.New("invalid idempotency key")
var ErrWindow = errors.New("idempotency admission window closed")

func KeyTime(key string) (time.Time, error) {
	if len(key) != 49 || key[16] != '_' || strings.ToLower(key[17:]) != key[17:] {
		return time.Time{}, ErrKey
	}
	if _, e := hex.DecodeString(key[17:]); e != nil {
		return time.Time{}, ErrKey
	}
	t, e := time.Parse(KeyLayout, key[:16])
	if e != nil || t.Format(KeyLayout) != key[:16] {
		return time.Time{}, ErrKey
	}
	return t, nil
}

// AdmitNew is ONLY for missing receipts, never for a retry of an unknown outcome.
func AdmitNew(key string, now, restoreEpoch time.Time) error {
	t, e := KeyTime(key)
	if e != nil {
		return e
	}
	if t.Before(restoreEpoch) || t.Before(now.Add(-15*time.Minute)) || t.After(now.Add(2*time.Minute)) {
		return ErrWindow
	}
	return nil
}
func writePart(h hash.Hash, p []byte) {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(p)))
	h.Write(n[:])
	h.Write(p)
}

// Verifier accepts already-canonicalized request bytes. A canonicalization
// contract, key management, receipt persistence and replay resolution remain gates.
func Verifier(key []byte, owner, epoch, method, path string, canonical []byte) ([32]byte, error) {
	if len(key) != 32 {
		return [32]byte{}, errors.New("invalid verifier key")
	}
	h := hmac.New(sha256.New, key)
	for _, part := range [][]byte{[]byte("pvo-receipt-v1"), []byte(owner), []byte(epoch), []byte(method), []byte(path), canonical} {
		writePart(h, part)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}
