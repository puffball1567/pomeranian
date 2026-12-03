// Package nativefailstoptest observes generated fail-stop paths without
// deliberately faulting native processes. It is shared only by test harnesses,
// including integration tests in separate modules.
package nativefailstoptest

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
)

const ExitCode = 86

// ObserveCPP replaces only the terminal fault instruction in a test-local
// copy. All guards, operands and evaluation order remain unchanged. _Exit
// preserves fail-stop's lack of stack unwinding; it is not error recovery.
// Production emitters have no observer option and still emit hardware traps.
func ObserveCPP(code []byte) ([]byte, error) {
	declaration := []byte(`[[noreturn, maybe_unused]] static inline void kir_trap() noexcept { __builtin_trap(); }`)
	if bytes.Count(code, declaration) != 1 {
		return nil, fmt.Errorf("expected exactly one generated fail-stop declaration")
	}
	replacement := []byte(fmt.Sprintf("::std::_Exit(%d);", ExitCode))
	prototype := []byte("extern \"C\" void __builtin_trap();")
	pieces := bytes.Split(code, prototype)
	for i, piece := range pieces {
		pieces[i] = bytes.ReplaceAll(piece, []byte("__builtin_trap();"), replacement)
	}
	observed := bytes.Join(pieces, prototype)
	return append([]byte("#include <cstdlib>\n"), observed...), nil
}

// Stopped rejects arbitrary exit codes, signals and timeouts rather than
// mistaking an unrelated native crash for successful guard verification.
func Stopped(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == ExitCode
}
