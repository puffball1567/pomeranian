package koichirochecks

import (
	"regexp"
	"strings"
)

// ReallocMarker is kept in the emitted C++ and removed from its check copy.
const ReallocMarker = "/* @realloc */"
const UnsafeReviewMarker = "/* @unsafe */"

var commentOrLiteral = regexp.MustCompile(`(?s:/\*.*?\*/)|//[^\r\n]*|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'`)

// UnvouchRealloc retains locations and string literals while disabling the
// annotation for the authoritative check.
func UnvouchRealloc(source string) (string, int) {
	return disableMarker(source, ReallocMarker)
}

// UnvouchUnsafeReview disables review marks while preserving source positions.
func UnvouchUnsafeReview(source string) (string, int) {
	return disableMarker(source, UnsafeReviewMarker)
}

func disableMarker(source, marker string) (string, int) {
	count := 0
	code := commentOrLiteral.ReplaceAllStringFunc(source, func(token string) string {
		if token != marker {
			return token
		}
		count++
		return strings.Repeat(" ", len(token))
	})
	return code, count
}
