package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

type compilerMemoryCase struct {
	source string
	reject bool
}

func checkFrontendCompilerMemory(t *testing.T, source string) {
	t.Helper()
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{{source, false}})
}

func checkFrontendCompilerMemoryCases(t *testing.T, cases []compilerMemoryCase) {
	t.Helper()
	checkFrontendCompilerMemoryMode(t, cases, false)
}

func checkFrontendCompilerMemoryMode(t *testing.T, cases []compilerMemoryCase, library bool, frontendArgs ...string) {
	t.Helper()
	plain := buildFrontend(t)
	expected := make([][]byte, len(cases))
	for i, test := range cases {
		args := append([]string(nil), frontendArgs...)
		if library {
			args = append(args, "--library")
		}
		out, diagnostic, err := invoke(t, plain, test.source, args...)
		if test.reject {
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("rejection baseline: %v %s", err, diagnostic)
			}
			expected[i] = []byte(diagnostic)
		} else {
			if err != nil || diagnostic != "" {
				t.Fatalf("baseline: %v %s", err, diagnostic)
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
			for i, test := range cases {
				t.Run(fmt.Sprint(i), func(t *testing.T) {
					ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
					defer cancel()
					command := exec.CommandContext(ctx, binary)
					if mode == "valgrind" {
						command = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
					}
					command.Args = append(command.Args, frontendArgs...)
					if library {
						command.Args = append(command.Args, "--library")
					}
					command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
					command.Stdin = strings.NewReader(test.source)
					got, err := command.CombinedOutput()
					validExit := err == nil
					if test.reject {
						exit, ok := err.(*exec.ExitError)
						validExit = ok && exit.ExitCode() == 1
					}
					if !validExit || !bytes.Equal(got, expected[i]) {
						t.Fatalf("compiler memory check: %v (deadline: %v) %s", err, ctx.Err(), got)
					}
				})
			}
		})
	}
}
