package kenbigate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-to-nim/internal/kenbichecks"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const boxAllocatorDeclaration = "// @allocator kir_box_family { alloc: kir_box_family_allocate, free: delete }"

func validateBoxAllocatorFamily(data []byte, code string) error {
	var report struct {
		Resources []struct {
			Name                                  string
			Alloc, Free, Realloc, FreeReturnsNull []string
			DeclLine                              int
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Kenbi allocator family report: %w", err)
	}
	lines := strings.Split(code, "\n")
	found := false
	for _, resource := range report.Resources {
		if resource.Name != "kir_box_family" {
			continue
		}
		if found || !slices.Equal(resource.Alloc, []string{"kir_box_family_allocate"}) ||
			!slices.Equal(resource.Free, []string{"delete"}) || len(resource.Realloc) != 0 || len(resource.FreeReturnsNull) != 0 ||
			resource.DeclLine < 1 || resource.DeclLine > len(lines) || lines[resource.DeclLine-1] != boxAllocatorDeclaration {
			return fmt.Errorf("Kenbi reported a different generated Box allocator family")
		}
		found = true
	}
	if !found {
		return fmt.Errorf("Kenbi omitted the generated Box allocator family")
	}
	return nil
}

// Both release expressions refer to the real allocator emitted in the input
// unit. Analyze this copy only. Neither control is built or executed.
const boxAllocatorPairControl = `
#include <cstdlib>
namespace {
[[maybe_unused]] void kir_kenbi_check_box_allocator() noexcept {
  int* kir_kenbi_matching_payload = kir_box_family_allocate(41);
  delete kir_kenbi_matching_payload;
  int* kir_kenbi_mismatched_payload = kir_box_family_allocate(42);
  std::free(kir_kenbi_mismatched_payload);
}
}
`

func verifyBoxAllocatorPair(ctx context.Context, o Options) error {
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	data = append(data, boxAllocatorPairControl...)
	data = (o.Checks &^ kenbichecks.Mandatory).Annotate(append(data, ImplementationOptIns...))
	path := filepath.Join(o.WorkDir, "kenbi-box-allocator.cpp")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Kenbi did not reject the Box allocator release control: %v", err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	mismatches := 0
	for _, finding := range report.Findings {
		if finding.Code == "LLM_REVIEW" && finding.Severity == "advisory" {
			continue
		}
		if finding.Code != "WRONG_DEALLOCATOR" || finding.Severity != "error" || finding.File != path ||
			!strings.Contains(finding.Message, "'kir_kenbi_mismatched_payload'") || !strings.Contains(finding.Message, "'kir_box_family'") {
			return fmt.Errorf("unexpected Kenbi Box allocator control finding %s at line %d", finding.Code, finding.Line)
		}
		mismatches++
	}
	if mismatches != 1 {
		return fmt.Errorf("Kenbi did not identify the mismatched Box deallocator")
	}
	return nil
}
