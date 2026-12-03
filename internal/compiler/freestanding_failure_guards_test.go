package compiler

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFreestandingDivisionByZeroGuardEmission(t *testing.T) {
	checkFreestandingFailureGuards(t, "p0_freestanding_direct_c_divzero",
		"if (right == UINT64_C(0)) go_integer_divide_by_zero();",
		"if right == T(0): goFreestandingTrap()")
}

func TestFreestandingNegativeShiftGuardEmission(t *testing.T) {
	checkFreestandingFailureGuards(t, "p0_freestanding_direct_c_negative_shift",
		"if (sign_bit != UINT64_C(0) && (count & sign_bit) != UINT64_C(0)) go_negative_shift_count();",
		"if count < 0: goFreestandingTrap()")
}

// Legacy C/Nim checks verify recovered Go failures and emitted, compiled guards.
// They never link or invoke the deliberately faulting native entry. Runtime
// failure-path equivalence is checked separately with observed C++ stops.
func checkFreestandingFailureGuards(t *testing.T, fixtureName, cGuard, nimGuard string) {
	t.Helper()
	fixture := filepath.Join("testdata", fixtureName)
	goBaseline := exec.Command("go", "test", "./"+filepath.ToSlash(fixture))
	goBaseline.Env = os.Environ()
	if os.Getenv("GOCACHE") == "" {
		goBaseline.Env = append(goBaseline.Env, "GOCACHE="+filepath.Join(t.TempDir(), "go-cache"))
	}
	if output, err := goBaseline.CombinedOutput(); err != nil {
		t.Fatalf("recovered Go failure baseline: %v\n%s", err, output)
	}
	profile := writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON))
	for _, backend := range []Backend{BackendC, BackendDirectC} {
		t.Run(string(backend), func(t *testing.T) {
			if _, err := exec.LookPath("cc"); err != nil {
				t.Skip("C compiler unavailable")
			}
			if backend == BackendC {
				if _, err := exec.LookPath("nim"); err != nil {
					t.Skip("Nim unavailable")
				}
			}
			artifacts, diagnostics := BuildDirWithOptions(context.Background(), fixture, t.TempDir(),
				BuildOptions{Backend: backend, TargetProfilePath: profile})
			if len(diagnostics) != 0 {
				t.Fatal(formatDiagnostics(diagnostics))
			}
			path, guard := artifacts.FreestandingCSource, cGuard
			if backend == BackendC {
				path, guard = artifacts.NimSource, nimGuard
			}
			source, err := os.ReadFile(path)
			if err != nil || !bytes.Contains(source, []byte(guard)) || !bytes.Contains(source, []byte("__builtin_trap")) {
				t.Fatalf("%s compiled failure guard missing: %v", backend, err)
			}
		})
	}
}
