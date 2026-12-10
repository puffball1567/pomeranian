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

const boxFreesMarker = "// @frees(payload)"
const boxDeleteStatement = "\n  delete payload;\n"
const boxGuardPrefix = "  [[maybe_unused]] kir_box_release_guard<"

func validateBoxFreesContract(data []byte, path, code string, guards int) error {
	if count := strings.Count(code, "\n"+boxGuardPrefix); count != guards {
		return fmt.Errorf("generated C++ contains %d of %d @frees scope guards", count, guards)
	}
	var report struct {
		Contracts []struct {
			Function, Effect, Param, File, DeclaredBy, Status string
			Line                                              int
			ImplementationSeen                                bool
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Koichiro Box release contract: %w", err)
	}
	lines := strings.Split(code, "\n")
	found := false
	for _, c := range report.Contracts {
		if c.Function != "kir_release_box_payload" || c.Effect != "@frees" {
			continue
		}
		file, err := filepath.Abs(c.File)
		if err != nil {
			return err
		}
		if found || file != path || c.Param != "payload" || c.DeclaredBy != "inline" || c.Status != "verified" ||
			!c.ImplementationSeen || c.Line < 2 || c.Line > len(lines) || lines[c.Line-2] != boxFreesMarker {
			return fmt.Errorf("Koichiro reported an unverified generated Box @frees contract")
		}
		found = true
	}
	if !found {
		return fmt.Errorf("Koichiro omitted the generated Box @frees contract")
	}
	return nil
}

// Remove the release from a separate copy of the emitted sink. Keep its
// signature and annotation so Koichiro must report the unfulfilled contract.
func verifyBoxFreesControl(ctx context.Context, o Options) error {
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	code := string(data)
	start, _, found := strings.Cut(code, boxFreesMarker+"\n")
	if !found || strings.Count(code, boxDeleteStatement) != 1 {
		return fmt.Errorf("generated C++ is missing the checked Box release")
	}
	declaration := strings.Count(start, "\n") + 2
	control := strings.Replace(code, boxDeleteStatement, "\n  (void)payload;\n", 1)
	path := filepath.Join(o.WorkDir, "koichiro-box-frees.cpp")
	if err := os.WriteFile(path, []byte(control), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the Box @frees control: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, f := range report.Findings {
		if f.Code == "CONTRACT_NOT_HONORED" && f.Severity == "error" && f.File == path && f.Line == declaration && strings.Contains(f.Message, "'payload'") {
			return nil
		}
	}
	return fmt.Errorf("Koichiro missed the unfulfilled Box @frees contract at line %d", declaration)
}
