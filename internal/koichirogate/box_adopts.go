package koichirogate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const boxAdoptionMarker = "// @adopts(payload)"

func validateBoxAdoptionContracts(data []byte, path, code string, ids []string) error {
	var report struct {
		Contracts []struct {
			Function, Effect, Param, File, DeclaredBy, Status string
			Line                                              int
			ImplementationSeen                                bool
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Koichiro Box adoption contracts: %w", err)
	}
	expected := make(map[string]bool, len(ids))
	for _, id := range ids {
		expected["kir_adopt_box_"+id] = true
	}
	lines := strings.Split(code, "\n")
	for _, c := range report.Contracts {
		if c.Effect != "@adopts" || !strings.HasPrefix(c.Function, "kir_adopt_box_") {
			continue
		}
		file, err := filepath.Abs(c.File)
		if err != nil {
			return err
		}
		// The backend implements the sink with unique_ptr. Koichiro may classify
		// standard-library calls in its body as green. The raw pointer flow
		// reaching that exact sink must still be independently verified.
		if !expected[c.Function] || file != path || c.Param != "payload" ||
			c.DeclaredBy != "inline" || !c.ImplementationSeen || (c.Status != "green" && c.Status != "verified") ||
			c.Line < 2 || c.Line > len(lines) || lines[c.Line-2] != boxAdoptionMarker ||
			!strings.HasPrefix(lines[c.Line-1], "static void "+c.Function+"(") {
			return fmt.Errorf("Koichiro reported an unchecked or unexpected Box @adopts contract for %s", c.Function)
		}
		delete(expected, c.Function)
	}
	for _, id := range ids {
		if name := "kir_adopt_box_" + id; expected[name] {
			return fmt.Errorf("Koichiro omitted the generated Box @adopts contract for %s", name)
		}
	}
	return nil
}

// Releasing the payload after adoption must fail in a checker-only copy of
// the emitted implementation. This control is never sent to the compiler.
func verifyBoxAdoptions(ctx context.Context, o Options, coverage Coverage) error {
	body, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	code := string(body)
	deletes := make(map[int]string, len(o.BoxAdoptionIDs))
	for _, id := range o.BoxAdoptionIDs {
		if err := requireVerifiedFlows(coverage, "@adopts", "kir_push_adopted_box_"+id); err != nil {
			return err
		}
		symbol := "kir_adopted_payload_" + id
		call := "  kir_adopt_box_" + id + "(target, " + symbol + ");\n"
		if strings.Count(code, call) != 1 {
			return fmt.Errorf("generated C++ is missing the Box adoption call for %s", id)
		}
		code = strings.Replace(code, call, call+"  delete "+symbol+";\n", 1)
	}
	for index, line := range strings.Split(code, "\n") {
		symbol, ok := strings.CutPrefix(line, "  delete kir_adopted_payload_")
		if ok {
			deletes[index+1] = "kir_adopted_payload_" + strings.TrimSuffix(symbol, ";")
		}
	}
	if len(deletes) != len(o.BoxAdoptionIDs) {
		return fmt.Errorf("generated Box adoption control has unexpected release sites")
	}
	path := filepath.Join(o.WorkDir, "koichiro-box-adopts.cpp")
	if err := os.WriteFile(path, []byte(code), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the Box @adopts control: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, f := range report.Findings {
		symbol := deletes[f.Line]
		if symbol != "" && f.Code == "DOUBLE_FREE" && f.Severity == "error" && f.File == path &&
			strings.Contains(f.Message, "'"+symbol+"'") {
			delete(deletes, f.Line)
		}
	}
	if len(deletes) != 0 {
		return fmt.Errorf("Koichiro missed %d inserted releases after Box adoption", len(deletes))
	}
	return nil
}
