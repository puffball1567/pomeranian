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

func verifyBoxFinally(ctx context.Context, o Options, coverage Coverage) error {
	if len(o.Files) != 1 {
		return fmt.Errorf("@goto_finally requires one generated C++ implementation")
	}
	for _, id := range o.BoxFinallyIDs {
		if err := requireVerifiedFlows(coverage, "@goto_finally", "kir_insert_box_with_cleanup_"+id); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	control, pending, err := bypassBoxCleanup(string(data), o.BoxFinallyIDs)
	if err != nil {
		return err
	}
	path := filepath.Join(o.WorkDir, "koichiro-bypassed-cleanup.cpp")
	if err := os.WriteFile(path, []byte(control), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the bypassed Box cleanup: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, f := range report.Findings {
		resource := pending[f.Line]
		if resource != "" && f.File == path && f.Code == "FINALLY_BYPASSED" && f.Severity == "error" &&
			strings.Contains(f.Message, "'"+resource+"'") {
			delete(pending, f.Line)
		}
	}
	if len(pending) != 0 {
		return fmt.Errorf("Koichiro omitted a bypassed Box cleanup finding (%d missing)", len(pending))
	}
	return nil
}

// Only the checker sees this copy. A rejected index returns before releasing
// its allocated payload, while the original cleanup label remains present.
func bypassBoxCleanup(code string, ids []string) (string, map[int]string, error) {
	expected := make(map[string]bool, len(ids))
	for _, id := range ids {
		expected[id] = true
	}
	lines := strings.Split(code, "\n")
	pending := make(map[int]string, len(ids))
	for i, line := range lines {
		rest, found := strings.CutPrefix(line, "  // @mem kir_box_insert_")
		if !found {
			continue
		}
		id, _, _ := strings.Cut(rest, " {")
		if !expected[id] || i+7 >= len(lines) || lines[i+4] != "  goto kir_box_insert_cleanup;" ||
			lines[i+5] != "  // @goto_finally" || lines[i+6] != "kir_box_insert_cleanup:" ||
			lines[i+7] != "  delete kir_insert_payload_"+id+";" {
			return "", nil, fmt.Errorf("generated C++ contains an unexpected Box cleanup for %s", id)
		}
		delete(expected, id)
		pending[i+2] = "kir_box_insert_" + id
		lines[i+4] = "  return false;"
	}
	if len(expected) != 0 {
		return "", nil, fmt.Errorf("generated C++ is missing %d Box cleanup labels", len(expected))
	}
	return strings.Join(lines, "\n"), pending, nil
}
