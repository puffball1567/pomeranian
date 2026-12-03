package kenbigate

import (
	"context"
	"errors"
	"fmt"
	"go-to-nim/internal/kenbichecks"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const variantProjectionMarker = "// @variant(item->payload.value: item->tag == 1)"

func verifyVariantControl(ctx context.Context, o Options) error {
	if len(o.Files) != 1 || o.Checks&kenbichecks.TaggedUnions == 0 {
		return fmt.Errorf("@variant requires one generated implementation with file-wide type checking")
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	control, pending, err := unguardVariantProjections(string(data), o.VariantPayloads)
	if err != nil {
		return err
	}
	path := filepath.Join(o.WorkDir, "kenbi-unguarded-variant.cpp")
	if err := os.WriteFile(path, []byte(control), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Kenbi did not reject the unguarded variant projections: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, f := range report.Findings {
		if f.File == path && f.Code == "TYPE_CONFUSION" && f.Severity == "error" &&
			strings.Contains(f.Message, "'item->payload.value'") {
			delete(pending, f.Line)
		}
	}
	if len(pending) != 0 {
		return fmt.Errorf("Kenbi omitted an unguarded variant projection finding (%d missing)", len(pending))
	}
	return nil
}

// Leave the contract and member access in place, but remove the discriminant
// proof in a checker-only copy of every concrete projection.
func unguardVariantProjections(code string, payloads []string) (string, map[int]bool, error) {
	expected := make(map[string]bool, len(payloads))
	for _, payload := range payloads {
		expected[payload] = true
	}
	lines := strings.Split(code, "\n")
	pending := make(map[int]bool, len(payloads))
	for i, line := range lines {
		if line != variantProjectionMarker || i+1 >= len(lines) {
			continue
		}
		_, tail, found := strings.Cut(lines[i+1], " kir_variant_project_")
		if !found {
			continue
		}
		payload, _, _ := strings.Cut(tail, "(")
		if !expected[payload] || i+3 >= len(lines) ||
			lines[i+2] != "  if (item->tag == 1) {" || lines[i+3] != "    const auto value = item->payload.value;" {
			return "", nil, fmt.Errorf("generated C++ contains an invalid @variant projection for %s", payload)
		}
		delete(expected, payload)
		pending[i+4] = true
		lines[i+2] = "  if (true) {"
	}
	if len(expected) != 0 {
		return "", nil, fmt.Errorf("generated C++ is missing %d @variant projections", len(expected))
	}
	return strings.Join(lines, "\n"), pending, nil
}
