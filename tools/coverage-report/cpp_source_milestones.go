package main

import (
	"fmt"
	"strings"
)

// Version 1 is a bounded array/iteration workstream, not another language-wide
// denominator. Preserve its goals when adding evidence or changing status.
func cppArrayMilestones() []backendCapability {
	specs := []struct{ id, goal, file, test, impl string }{
		{"array-basics", "Fixed scalar array construction, checked access and value copies.", "arrays_test.go", "TestCPPFrontendArraysDifferential", "arrays.cpp"},
		{"array-nesting", "Nested scalar arrays and indexed updates through rank eight.", "nested_arrays_test.go", "TestCPPFrontendNestedArraysDifferential", "arrays.cpp"},
		{"array-aliases", "Transparent fixed-array aliases and composed shape limits.", "array_aliases_test.go", "TestCPPFrontendArrayAliasRejections", "type_aliases.cpp"},
		{"array-equality", "Value equality for matching fixed integer/boolean arrays.", "array_equality_test.go", "TestCPPFrontendArrayEqualityDifferential", "check.cpp"},
		{"array-for-of", "Fixed-array snapshot iteration with per-iteration value bindings.", "range_loops_test.go", "TestCPPFrontendRangeLoopsDifferential", "range_lower.cpp"},
		{"array-logical-updates", "Short-circuit logical compound assignment on boolean array elements.", "array_logical_test.go", "TestCPPFrontendArrayLogicalDifferential", "array_logical_lower.cpp"},
		{"array-destructuring", "Fixed-array value destructuring with checked shape and single evaluation.", "destructuring_test.go", "TestCPPFrontendDestructuringDifferential", "destructure_lower.cpp"},
		{"array-indexed-iteration", "Index-and-value bindings for fixed-array iteration.", "indexed_range_test.go", "TestCPPFrontendIndexedRangeDifferential", "range_lower.cpp"},
	}
	var rows []backendCapability
	for _, s := range specs {
		r := pendingBackend(s.id, s.goal)
		if s.test != "" {
			r.Status = syntaxSupported
			r.SourceStatus = syntaxSupported
			r.Scope = s.goal
			r.Remaining = ""
			r.Implementation = []string{"frontend/cpp/" + s.impl}
			r.Evidence = []backendEvidence{{"internal/cppfrontendtest/" + s.file, s.test}}
		}
		rows = append(rows, r)
	}
	return rows
}

func validateCPPSourceMilestones(root string, rows []backendCapability) error {
	validation := append([]backendCapability(nil), rows...)
	for i, r := range rows {
		if r.Status != r.SourceStatus {
			return fmt.Errorf("inconsistent milestone source status: %s", r.ID)
		}
		for _, path := range r.Implementation {
			if !strings.HasPrefix(path, "frontend/cpp/") {
				return fmt.Errorf("non-source milestone implementation: %s", path)
			}
		}
		for _, e := range r.Evidence {
			if !strings.HasPrefix(e.Path, "internal/cppfrontendtest/") {
				return fmt.Errorf("non-source milestone evidence: %s", e.Path)
			}
		}
		validation[i].SourceStatus = syntaxUnsupported
	}
	return validateBackendCatalog(root, validation)
}

func formatCPPArrayMilestones() string {
	return formatCPPSourceMilestones("Array/iteration", "fixed-array for-of: **4/8**", cppArrayMilestones())
}

func formatCPPSourceMilestones(title, baseline string, rows []backendCapability) string {
	p := summarizeBackend("source-milestones-v1", rows)
	var out strings.Builder
	fmt.Fprintf(&out, "### %s milestones (version 1)\n\nCompleted usable milestones: **%d/%d**. Baseline immediately before %s. This bounded workstream makes incremental delivery visible; it is not overall language completion, test coverage or effort weighting. IDs/goals are fixed for version 1; new denominator changes require a new version.\n\n", title, p.Supported, p.Total, baseline)
	if p.Partial > 0 {
		fmt.Fprintf(&out, "Including usable partial milestones: **%d/%d (%.1f%%)**; **%d** partial milestones retain explicitly listed restrictions.\n\n", p.Supported+p.Partial, p.Total, p.ReachPercent, p.Partial)
	}
	out.WriteString("| Milestone | Status | Evidence |\n| --- | --- | --- |\n")
	for _, r := range rows {
		evidence := "Pending"
		if len(r.Evidence) > 0 {
			e := r.Evidence[0]
			evidence = fmt.Sprintf("[%s](../%s)", e.Test, e.Path)
		}
		fmt.Fprintf(&out, "| `%s`: %s | %s | %s |\n", r.ID, r.Goal, r.Status, evidence)
	}
	for _, r := range rows {
		if r.Status == syntaxPartial {
			fmt.Fprintf(&out, "\nPartial `%s`: %s Remaining: %s\n", r.ID, r.Scope, r.Remaining)
		}
	}
	return out.String() + "\n"
}
