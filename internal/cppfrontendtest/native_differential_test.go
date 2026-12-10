package cppfrontendtest

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
)

// The native fixtures use zero to report a failed reference assertion.
func nativeReferenceResult(t *testing.T, ctx context.Context, reference string) string {
	t.Helper()
	checkNativeOwnerKoichiro(t, reference)
	var want string
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(t.TempDir(), "reference")
		if out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", opt, reference, "-o", binary).CombinedOutput(); err != nil {
			t.Fatalf("handwritten C++ at %s: %v\n%s", opt, err, out)
		}
		out, err := exec.CommandContext(ctx, binary).Output()
		if err != nil || len(out) == 0 || string(out) == "0\n" || (want != "" && string(out) != want) {
			t.Fatalf("handwritten C++ result at %s: %q, %v", opt, out, err)
		}
		want = string(out)
	}
	return want
}
