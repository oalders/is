package main

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

// sanitize drops control characters, so that untrusted text can't drive the
// terminal. The rest of an escape sequence stays, so that nothing is hidden.
func sanitize(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}

// sanitizingWriter relies on Kong writing whole lines, as a rune split across
// two writes would be mangled.
type sanitizingWriter struct{ out io.Writer }

func (w sanitizingWriter) Write(p []byte) (int, error) {
	if _, err := io.WriteString(w.out, sanitize(string(p))); err != nil {
		return 0, fmt.Errorf("write sanitized output: %w", err)
	}
	return len(p), nil
}
