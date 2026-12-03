package nativefailstoptest

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"testing"
)

func TestObserverReplacesOnlyTerminalInstructions(t *testing.T) {
	input := []byte(`extern "C" void __builtin_trap();
[[noreturn, maybe_unused]] static inline void kir_trap() noexcept { __builtin_trap(); }
void invoke(){if (!callback) __builtin_trap(); if (index >= length) kir_trap();}`)
	original := bytes.Clone(input)
	observed, err := ObserveCPP(input)
	if err != nil || !bytes.Equal(input, original) {
		t.Fatalf("observer changed input: %v", err)
	}
	if bytes.Count(observed, []byte("__builtin_trap")) != 1 ||
		!bytes.Contains(observed, []byte("extern \"C\" void __builtin_trap();")) ||
		bytes.Count(observed, []byte("::std::_Exit(86);")) != 2 ||
		!bytes.Contains(observed, []byte("if (index >= length) kir_trap();")) {
		t.Fatalf("observer changed guard structure: %s", observed)
	}
}

func TestObserverRejectsUnrecognizedEmitter(t *testing.T) {
	declaration := `[[noreturn, maybe_unused]] static inline void kir_trap() noexcept { __builtin_trap(); }`
	for _, input := range []string{"", "void trap(){__builtin_trap();}", declaration + declaration} {
		if out, err := ObserveCPP([]byte(input)); err == nil || out != nil {
			t.Fatalf("unrecognized emitter accepted: %q", input)
		}
	}
	if Stopped(nil) {
		t.Fatal("ordinary success mistaken for observed fail-stop")
	}
}

func TestStoppedRequiresDedicatedNormalExit(t *testing.T) {
	for _, code := range []int{0, 1, ExitCode, 87, 90, 99} {
		err := exec.Command("sh", "-c", "exit "+strconv.Itoa(code)).Run()
		if Stopped(err) != (code == ExitCode) {
			t.Fatalf("unexpected acceptance of exit %d: %v", code, err)
		}
		if err != nil && Stopped(fmt.Errorf("wrapped: %w", err)) != (code == ExitCode) {
			t.Fatalf("unexpected acceptance of wrapped exit %d", code)
		}
	}
}
