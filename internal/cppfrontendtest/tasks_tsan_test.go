package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A deterministic address layout avoids probing known sanitizer startup
// address-space conflicts. If the host forbids it, do not launch the runtime.
// This is a controlled exclusion, not evidence of race freedom.
func requireTaskTSan(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("task TSan stable-layout control is currently Linux amd64 only")
	}
	launcher, err := exec.LookPath("setarch")
	if err != nil {
		t.Skip("task TSan deterministic address-layout launcher unavailable")
	}
	dir := t.TempDir()
	path, binary := filepath.Join(dir, "race.cpp"), filepath.Join(dir, "race")
	source := `#include <thread>
static int value=0;
int main(){std::thread a([]{value=1;});std::thread b([]{value=2;});a.join();b.join();return value==0;}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "g++", "-std=c++20", "-pthread", "-fsanitize=thread", "-fno-pie", "-no-pie", path, "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("TSan positive-control build: %v %s", err, out)
	}
	prefix := []string{launcher, "x86_64", "-R"}
	cmd := exec.CommandContext(ctx, prefix[0], append(prefix[1:], binary)...)
	cmd.Env = append(os.Environ(), "TSAN_OPTIONS=halt_on_error=1:exitcode=66")
	out, err := cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if ok && exit.ExitCode() == 1 && strings.Contains(string(out), "setarch:") && strings.Contains(string(out), "Operation not permitted") {
		t.Skip("task TSan deterministic address layout forbidden by host; runtime not launched, no race-free evidence")
	}
	if ok && exit.ExitCode() == 66 && strings.Contains(string(out), "FATAL: ThreadSanitizer: unexpected memory mapping") {
		t.Skip("TSan positive-control runtime has an address-space conflict; no race-free evidence")
	}
	if !ok || exit.ExitCode() != 66 || !strings.Contains(string(out), "WARNING: ThreadSanitizer: data race") {
		t.Fatalf("TSan positive control did not detect the race: %v %s", err, out)
	}
	return prefix
}
