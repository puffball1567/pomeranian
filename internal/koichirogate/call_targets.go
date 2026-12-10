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

// Alter the target set on a static copy of the emitted file. The original
// initializer must become a violation on the same declaration in Koichiro.
func verifyCallTargetSets(ctx context.Context, o Options) error {
	if len(o.Files) != 1 {
		return fmt.Errorf("@calls requires one generated C++ implementation")
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	expected := map[int]string{}
	for i, text := range lines[:len(lines)-1] {
		if !strings.HasPrefix(strings.TrimSpace(text), "// @calls(") ||
			!strings.HasPrefix(strings.TrimSpace(lines[i+1]), "[[maybe_unused]] ") {
			continue
		}
		_, initializer, ok := strings.Cut(strings.TrimSpace(lines[i+1]), " = &")
		target, terminated := strings.CutSuffix(initializer, ";")
		if !ok || !terminated {
			return fmt.Errorf("invalid generated @calls declaration at line %d", i+2)
		}
		expected[i+2] = target
		lines[i] = "// @calls(kir_koichiro_excluded_target)"
		if target == "kir_koichiro_excluded_target" {
			lines[i] = "// @calls(kir_koichiro_excluded_target_other)"
		}
	}
	if len(expected) != o.CallTargetSets {
		return fmt.Errorf("generated C++ contains %d of %d @calls declarations", len(expected), o.CallTargetSets)
	}
	path := filepath.Join(o.WorkDir, "koichiro-call-targets.cpp")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the generated @calls control: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, finding := range report.Findings {
		if target, ok := expected[finding.Line]; ok && finding.File == path && finding.Severity == "error" &&
			finding.Code == "UNDECLARED_FN_TARGET" && strings.Contains(finding.Message, "assigned '"+target+"'") {
			delete(expected, finding.Line)
		}
	}
	if len(expected) != 0 {
		return fmt.Errorf("Koichiro missed %d disallowed initializers in generated @calls declarations", len(expected))
	}
	return nil
}
