package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func checkFrontendModuleMemoryCases(t *testing.T, cases []standardTextCompilerInput, extraArgs ...string) {
	t.Helper()
	plain := buildFrontend(t)
	expected := make([][]byte, len(cases))
	for i, c := range cases {
		out, diagnostic, err := invoke(t, plain, "", append([]string{"--source-file", c.path}, extraArgs...)...)
		if c.reject {
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("module rejection baseline %d: %v %s", i, err, diagnostic)
			}
			expected[i] = []byte(diagnostic)
		} else {
			if err != nil || diagnostic != "" {
				t.Fatalf("module baseline %d: %v %s", i, err, diagnostic)
			}
			expected[i] = out
		}
	}
	for _, mode := range []string{"asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			binary := plain
			if mode == "asan" {
				binary = buildFrontend(t, "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie")
			} else if mode == "lsan" {
				requireLSanRuntime(t)
				binary = buildFrontend(t, "-fsanitize=leak", "-fno-pie", "-no-pie")
			}
			for i, c := range cases {
				t.Run(fmt.Sprint(i), func(t *testing.T) {
					ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
					defer cancel()
					args := append([]string{"--source-file", c.path}, extraArgs...)
					cmd := exec.CommandContext(ctx, binary, args...)
					if mode == "valgrind" {
						cmd = exec.CommandContext(ctx, "valgrind", append([]string{"--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary}, args...)...)
					}
					cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
					got, err := cmd.CombinedOutput()
					valid := err == nil
					if c.reject {
						exit, ok := err.(*exec.ExitError)
						valid = ok && exit.ExitCode() == 1
					}
					if !valid || !bytes.Equal(got, expected[i]) {
						t.Fatalf("module memory check: %v (deadline: %v) %s", err, ctx.Err(), got)
					}
				})
			}
		})
	}
}
