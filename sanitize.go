package main

import (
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
