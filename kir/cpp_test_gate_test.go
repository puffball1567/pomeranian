package kir

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Native emitter regressions must inspect both generated and client code
// before invoking a C++ compiler. A missing checker is not a passing test.
func checkGeneratedCPPTestKenbi(t *testing.T, paths ...string) {
	t.Helper()
	checkGeneratedCPPTestKenbiFlags(t, nil, paths...)
}

func checkGeneratedCPPTestKenbiFlags(t *testing.T, flags []string, paths ...string) {
	t.Helper()
	checker := os.Getenv("KIR_KENBI")
	if checker == "" {
		t.Fatal("KIR_KENBI is required before generated C++ compilation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := append([]string{"--format=json"}, paths...)
	args = append(args, "--", "-std=c++20")
	args = append(args, flags...)
	out, err := exec.CommandContext(ctx, checker, args...).Output()
	var report struct {
		Tool     string            `json:"tool"`
		Version  int               `json:"version"`
		Findings []json.RawMessage `json:"findings"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(out, &report) != nil || report.Tool != "kenbi" || report.Version != 1 || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("generated C++ Kenbi gate: %v %s", err, out)
	}
}
