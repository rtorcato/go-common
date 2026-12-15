package text

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"ascii cut", "hello world", 8, "hello w…"},
		{"ascii fits", "hello", 10, "hello"},
		{"exactly max", "hello", 5, "hello"},
		{"one over max", "hello!", 5, "hell…"},
		{"multi-byte cut", "héllo wörld", 8, "héllo w…"},
		{"multi-byte fits", "héllo", 5, "héllo"},
		{"emoji cut", "😀😀😀😀😀", 3, "😀😀…"},
		{"emoji fits", "😀😀😀", 3, "😀😀😀"},
		{"max one", "hello", 1, "…"},
		{"max zero", "hello", 0, ""},
		{"max negative", "hello", -3, ""},
		{"empty", "", 5, ""},
		{"empty max zero", "", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.in, tt.max)
			if got != tt.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.in, tt.max, got, tt.want)
			}
		})
	}
}

func TestTruncateInvalidUTF8(t *testing.T) {
	tests := []struct {
		name string
		in   string
		max  int
	}{
		{"lone continuation byte", "ab\x80cd", 3},
		{"truncated rune at end", "abc\xe2\x82", 10},
		{"truncated rune at end, cut", "abcdef\xe2\x82", 4},
		{"only invalid bytes", "\xff\xfe\xfd", 2},
		{"invalid before multi-byte", "\xffé😀é", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.in, tt.max)
			if !utf8.ValidString(got) {
				t.Errorf("Truncate(%q, %d) = %q, which is not valid UTF-8", tt.in, tt.max, got)
			}
			if n := utf8.RuneCountInString(got); n > tt.max {
				t.Errorf("Truncate(%q, %d) = %q has %d runes, want at most %d", tt.in, tt.max, got, n, tt.max)
			}
		})
	}
}

func FuzzTruncate(f *testing.F) {
	for _, s := range []string{"", "hello world", "héllo wörld", "😀😀😀", "ab\x80cd", "\xff\xfe", "abc\xe2\x82"} {
		f.Add(s, 0)
		f.Add(s, 1)
		f.Add(s, 5)
		f.Add(s, 100)
	}
	f.Fuzz(func(t *testing.T, s string, max int) {
		got := Truncate(s, max)
		if !utf8.ValidString(got) {
			t.Fatalf("Truncate(%q, %d) = %q, which is not valid UTF-8", s, max, got)
		}
		if n := utf8.RuneCountInString(got); n > max && !(max <= 0 && n == 0) {
			t.Fatalf("Truncate(%q, %d) = %q has %d runes, want at most %d", s, max, got, n, max)
		}
		if max <= 0 && got != "" {
			t.Fatalf("Truncate(%q, %d) = %q, want empty", s, max, got)
		}
	})
}

func TestPrintable(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "hello", "hello"},
		{"empty", "", ""},
		{"multi-byte kept", "héllo 😀", "héllo 😀"},
		{"escape byte dropped", "\x1b[31mred\x1b[0m", "[31mred[0m"},
		{"osc sequence", "a\x1b]0;title\x07b", "a]0;titleb"},
		{"tab and newline dropped", "a\tb\nc\r\nd", "abcd"},
		{"nul and del dropped", "a\x00b\x7fc", "abc"},
		{"c1 control dropped", "a\u009bb", "ab"},
		{"only control", "\x1b\x07\n", ""},
		{"space kept", "a b", "a b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Printable(tt.in)
			if got != tt.want {
				t.Errorf("Printable(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestPrintableInvalidUTF8(t *testing.T) {
	got := Printable("ab\xffcd\x1b")
	if !utf8.ValidString(got) {
		t.Errorf("Printable returned invalid UTF-8: %q", got)
	}
	if strings.ContainsRune(got, 0x1b) {
		t.Errorf("Printable kept an ESC byte: %q", got)
	}
}

func TestPlural(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		word   string
		plural string
		want   string
	}{
		{"zero default", 0, "host", "", "hosts"},
		{"one default", 1, "host", "", "host"},
		{"two default", 2, "host", "", "hosts"},
		{"zero explicit", 0, "child", "children", "children"},
		{"one explicit", 1, "child", "children", "child"},
		{"two explicit", 2, "child", "children", "children"},
		{"negative", -1, "host", "", "hosts"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Plural(tt.n, tt.word, tt.plural)
			if got != tt.want {
				t.Errorf("Plural(%d, %q, %q) = %q, want %q", tt.n, tt.word, tt.plural, got, tt.want)
			}
		})
	}
}
