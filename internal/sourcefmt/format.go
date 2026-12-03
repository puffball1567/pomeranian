// Package sourcefmt formats whitespace without reconstructing source tokens.
package sourcefmt

import (
	"fmt"
	"strings"
)

// Format normalizes brace indentation and trailing whitespace in code.
// It preserves line breaks, inline spacing, and the contents of opaque tokens.
func Format(source string, limit int) (string, error) {
	var output strings.Builder
	output.Grow(len(source))
	lineStart, braces := true, 0
	for pos := 0; pos < len(source); {
		if output.Len() > limit {
			return "", fmt.Errorf("formatted source exceeds %d bytes", limit)
		}
		if horizontal(source[pos]) {
			start := pos
			for pos < len(source) && horizontal(source[pos]) {
				pos++
			}
			if !lineStart && pos < len(source) && !newline(source[pos]) {
				output.WriteString(source[start:pos])
			}
			continue
		}
		char := source[pos]
		if newline(char) {
			output.WriteByte(char)
			lineStart = true
			pos++
			continue
		}
		if lineStart {
			indent := braces
			if char == '}' && indent > 0 {
				indent--
			}
			output.WriteString(strings.Repeat("  ", min(indent, 128)))
			lineStart = false
		}
		end, opaque, err := skipOpaque(source, pos, 0)
		if err != nil {
			return "", err
		}
		if opaque {
			output.WriteString(source[pos:end])
			pos = end
			continue
		}
		switch char {
		case '{':
			braces++
		case '}':
			braces = max(0, braces-1)
		}
		output.WriteByte(char)
		pos++
	}
	if output.Len() > limit {
		return "", fmt.Errorf("formatted source exceeds %d bytes", limit)
	}
	return output.String(), nil
}

func horizontal(char byte) bool { return char == ' ' || char == '\t' }
func newline(char byte) bool    { return char == '\r' || char == '\n' }
