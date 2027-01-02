package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"CSI", "\x1b[31mred\x1b[0m", "[31mred[0m"},
		{"terminated OSC", "\x1b]0;title\x07after", "]0;titleafter"},
		{"unterminated OSC keeps the text after it", "\x1b]0;title after", "]0;title after"},
		{"BEL, CR and DEL", "a\x07b\rc\x7fd", "abcd"},
		{"C1 CSI", "a\u009b31mb", "a31mb"},
		{"raw C1 byte", "a\x9b31mb", "a\uFFFD31mb"},
		{"newline and tab kept", "a\n\tb", "a\n\tb"},
		{"non-ASCII kept", "né 日本 😀", "né 日本 😀"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, sanitize(tt.input))
		})
	}
}
