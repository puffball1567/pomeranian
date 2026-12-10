package cppfrontendtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Native inputs must pass their Koichiro gate before invoking this compiler helper.
func checkMixedNativeOutput(t *testing.T, dir, path, cUnit, cppUnit, input, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, []byte("\n// @koichiro file-wide ownership checking; no declaration follows this marker.\n")...)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata"}, path)
	for _, mode := range []string{"O0", "O2", "asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			flags := []string{"-fno-pie", "-gdwarf-4", "-Itestdata"}
			switch mode {
			case "O0", "O2":
				flags = append(flags, "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				flags = append(flags, "-O1", "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			case "lsan":
				flags = append(flags, "-O1", "-fsanitize=leak")
			default:
				flags = append(flags, "-O1")
			}
			object := filepath.Join(dir, mode+".o")
			args := append(append([]string{}, flags...), "-std=c11", "-pedantic-errors", "-c", cUnit, "-o", object)
			if out, err := exec.CommandContext(ctx, "clang", args...).CombinedOutput(); err != nil {
				t.Fatalf("C compile: %v %s", err, out)
			}
			binary := filepath.Join(dir, mode)
			args = append(append([]string{}, flags...), "-std=c++20", "-no-pie", path, cppUnit, object, "-o", binary)
			if out, err := exec.CommandContext(ctx, "clang++", args...).CombinedOutput(); err != nil {
				t.Fatalf("C/C++ link: %v %s", err, out)
			}
			cmd := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			cmd.Stdin = strings.NewReader(input)
			out, err := cmd.CombinedOutput()
			if err != nil || string(out) != want {
				t.Fatalf("C/C++ comparison: %v %s", err, out)
			}
		})
	}
}
