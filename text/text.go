// Package text holds small helpers for shaping strings in CLI output: rune-safe
// truncation, stripping control characters from untrusted text, and
// singular/plural words.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const ellipsis = "…"

// Truncate shortens s to at most max runes. When it has to cut, the result ends
// in "…", which counts towards max, so Truncate("hello world", 8) is "hello w…".
// It counts runes, not grapheme clusters, so a combining sequence or a
// multi-rune emoji can still be split between its runes. It never splits a
// rune. A max of zero or less returns "".
//
// Invalid UTF-8 in s is replaced with U+FFFD (one per run of bad bytes), so the
// result is always valid UTF-8.
func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, string(utf8.RuneError))
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	// Keep max-1 runes and leave room for the ellipsis.
	n := 0
	for i := range s {
		if n == max-1 {
			return s[:i] + ellipsis
		}
		n++
	}
	return s // unreachable: s has more than max runes
}

// Printable returns s without its control runes (unicode.IsControl), so
// untrusted text can't move the cursor or inject terminal escape sequences. It
// drops tabs and newlines too, so it suits a single line of output.
//
// Only the control rune is removed: the rest of an escape sequence, such as the
// "[31m" in "\x1b[31m", stays as plain text.
//
// Invalid UTF-8 in s is replaced with U+FFFD.
func Printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// Plural returns word when n is 1, and plural otherwise. When plural is empty
// it returns word with an "s" added.
func Plural(n int, word, plural string) string {
	if n == 1 {
		return word
	}
	if plural == "" {
		return word + "s"
	}
	return plural
}
