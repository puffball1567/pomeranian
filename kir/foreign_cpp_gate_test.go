package kir

import (
	"path/filepath"
	"strings"
	"testing"
)

// Check companion implementation units with the same supplied compiler flags,
// rather than treating an extra source filename as a Clang option.
func checkForeignCPPTestSources(t *testing.T, source string, flags []string) {
	t.Helper()
	paths := []string{source}
	var options []string
	for _, flag := range flags {
		ext := strings.ToLower(filepath.Ext(flag))
		if !strings.HasPrefix(flag, "-") && (ext == ".cpp" || ext == ".cc" || ext == ".cxx" || ext == ".c") {
			paths = append(paths, flag)
		} else {
			options = append(options, flag)
		}
	}
	checkGeneratedCPPTestKoichiroFlags(t, options, paths...)
}
