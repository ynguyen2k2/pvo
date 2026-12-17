// Package normalization implements the approved canonical-text policy. It never
// changes the captured original or decides whether two items are identical.
package normalization

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var (
	ErrInvalidText = errors.New("canonical text requires nonempty valid UTF-8 without NUL")
	// x/text NFC is stream-safe: it can insert combining grapheme joiners into
	// extremely long nonstarter sequences. Do not silently change such content.
	ErrStreamSafe = errors.New("canonical normalization would insert a combining grapheme joiner")
)

// Canonical converts CR/CRLF to LF, applies NFC, collapses whitespace within
// each line, and removes blank outer lines. Case, punctuation and interior
// line breaks are preserved. The Python reference treats U+001C..U+001F as
// whitespace in addition to Unicode White_Space; match that behavior.
func Canonical(raw string) (string, error) {
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
		return "", ErrInvalidText
	}
	text := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
	nfc := norm.NFC.String(text)
	if strings.Count(nfc, "\u034f") != strings.Count(text, "\u034f") {
		return "", ErrStreamSafe
	}
	lines := strings.Split(nfc, "\n")
	for i, line := range lines {
		var b strings.Builder
		pending := false
		for _, r := range line {
			if unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) {
				pending = b.Len() > 0
				continue
			}
			if pending {
				b.WriteByte(' ')
				pending = false
			}
			b.WriteRune(r)
		}
		lines[i] = b.String()
	}
	result := strings.Trim(strings.Join(lines, "\n"), "\n")
	if result == "" {
		return "", ErrInvalidText
	}
	return result, nil
}
