package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLibraryCLIArtifacts(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "api.km")
	if err := os.WriteFile(source, []byte("export function add(value: int64): int64 { return value + 1; }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	bridge := filepath.Join(dir, "bridge")
	args := []string{"build", "-buildvcs=false"}
	if modfile := os.Getenv("KIR_BRIDGE_MODFILE"); modfile != "" {
		args = append(args, "-modfile="+modfile)
	}
	args = append(args, "-o", bridge, ".")
	if out, err := exec.CommandContext(ctx, "go", args...).CombinedOutput(); err != nil {
		t.Skipf("CLI build unavailable in this environment: %v\n%s", err, out)
	}
	for _, backend := range []string{"go", "cpp"} {
		out, err := exec.CommandContext(ctx, bridge, "-backend", backend, "-library", "sample", source).CombinedOutput()
		if err != nil {
			t.Fatalf("library %s: %v\n%s", backend, err, out)
		}
		if len(out) == 0 || !strings.Contains(string(out), "add") {
			t.Fatalf("library %s did not contain public symbol: %s", backend, out)
		}
	}
	header, err := exec.CommandContext(ctx, bridge, "-backend", "cpp", "-library", "sample", "-header", source).CombinedOutput()
	if err != nil || !strings.Contains(string(header), "add") {
		t.Fatalf("C++ header: %v\n%s", err, header)
	}
}
