package koichirogate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Remove the modeled-back-edge markers in a checker-only copy. The actual
// jumps must be rejected at their exact source lines without the markers.
func verifyBackwardLoopControl(ctx context.Context, o Options) error {
	if len(o.Files) != 1 {
		return fmt.Errorf("@goto_backward requires one generated C++ implementation")
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	pending := make(map[int]bool)
	for index, line := range lines {
		code, found := strings.CutSuffix(line, " // @goto_backward")
		if found && strings.HasSuffix(code, "goto kir_backward_head;") {
			lines[index] = code
			pending[index+1] = true
		}
	}
	if len(pending) != o.BackwardLoops {
		return fmt.Errorf("generated C++ contains %d of %d marked back edges", len(pending), o.BackwardLoops)
	}
	path := filepath.Join(o.WorkDir, "koichiro-unmarked-backward.cpp")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the unmarked backward jumps: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, f := range report.Findings {
		if f.File == path && f.Code == "UNSTRUCTURED_GOTO" && f.Severity == "error" {
			delete(pending, f.Line)
		}
	}
	if len(pending) != 0 {
		return fmt.Errorf("Koichiro omitted an unmarked back edge finding (%d missing)", len(pending))
	}
	return nil
}
