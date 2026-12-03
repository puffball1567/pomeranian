package rejectimport

import "strings"

func Bad(value string) bool {
	return strings.Contains(value, "x")
}
