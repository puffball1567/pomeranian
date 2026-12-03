package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type cppSurfaceRow struct {
	ID    string `json:"id"`
	Layer string `json:"layer"`
	CPP   string `json:"cppCounterpart"`
	// Retain the catalog-v4 wire key independently of the product's display name.
	Source         string            `json:"hakuryuForm"`
	Acceptance     string            `json:"acceptance"`
	Parent         string            `json:"existingPlanGoal,omitempty"`
	Status         syntaxStatus      `json:"status"`
	CurrentScope   string            `json:"currentScope"`
	Remaining      string            `json:"remaining"`
	Implementation []string          `json:"implementation,omitempty"`
	Evidence       []backendEvidence `json:"evidence,omitempty"`
}

type cppSurfaceSummary struct {
	Layer       string `json:"layer"`
	Supported   int    `json:"supported"`
	Partial     int    `json:"partial"`
	Unsupported int    `json:"unsupported"`
}

type cppSurfaceReport struct {
	Version         int                  `json:"catalogVersion"`
	Metric          string               `json:"metric"`
	Fingerprint     string               `json:"goalFingerprint"`
	Excluded        []string             `json:"excluded"`
	Unenumerated    []string             `json:"notYetEnumerated"`
	Summary         []cppSurfaceSummary  `json:"summary"`
	SourcePlan      cppSourcePlanSummary `json:"sourcePlan"`
	PreviousCatalog *cppSurfaceBaseline  `json:"previousCatalog,omitempty"`
	Rows            []cppSurfaceRow      `json:"rows"`
}

func collectCPPSurface(root string) (cppSurfaceReport, error) {
	parents := map[string]backendCapability{}
	sourceRows := cppSourceCatalog()
	for _, row := range sourceRows {
		parents[row.ID] = row
	}
	report := cppSurfaceReport{Version: cppSurfaceCatalogVersion,
		PreviousCatalog: cppSurfaceVersion3Baseline(),
		SourcePlan:      sourcePlanSummary(sourceRows),
		Metric:          "selected C++/Pomeranian surface correspondence, not language completeness or effort",
		Excluded:        []string{"JavaScript dynamic coercion/prototypes/eval", "ECMAScript/TypeScript specification compatibility", "Node.js/npm package or event-loop compatibility"},
		Unenumerated:    []string{"Exhaustive C++ standard-library/header enumeration beyond the selected version 1 rows"},
	}
	for _, spec := range cppSurfaceSpecs() {
		row := cppSurfaceRow{ID: spec.ID, Layer: spec.Layer, CPP: spec.CPP, Source: spec.Source, Acceptance: spec.Acceptance, Parent: spec.Parent, Status: syntaxUnsupported, CurrentScope: "Not implemented in the independent source frontend.", Remaining: spec.Remaining}
		if !spec.Pending {
			parent, ok := parents[spec.Parent]
			if !ok {
				return report, fmt.Errorf("unknown surface parent: %s", spec.Parent)
			}
			row.Status, row.CurrentScope = parent.Status, parent.Scope
			row.Implementation, row.Evidence = parent.Implementation, parent.Evidence
		}
		if spec.ID == "is-finite" || spec.ID == "is-nan" || spec.ID == "is-infinite" || spec.ID == "sign-bit" {
			row.Status, row.CurrentScope = syntaxSupported, spec.Acceptance
			row.Implementation = []string{"frontend/cpp/floating_classification.cpp", "kir/floating_classification.go"}
			row.Evidence = floatingClassificationSourceEvidence()
		}
		row.Evidence = cppSurfaceEvidence(row.ID, row.Evidence)
		if row.ID == "enums" {
			row.Status = syntaxPartial
			row.CurrentScope = cppNativeEnumScope
			row.Implementation = []string{"frontend/cpp/native_enums.cpp", "frontend/cpp/source_type_exports.cpp", "kir/native_enums.go", "kir/native_objects.go", "kir/function_value.go", "kir/switch_validate.go", "frontend/cpp/dynamic_array_elements.cpp", "kir/dynamic_array_elements.go", "frontend/cpp/value_ordering.cpp", "kir/value_ordering.go", "kir/ordered_constraint.go", "frontend/cpp/map_types.cpp", "kir/map_key.go", "kir/map_emit.go", "internal/cppbindings/prelude.go", "internal/cppbindings/discovery_enums.go", "internal/cppbindings/discovery_classes.go"}
			row.Evidence = cppNativeEnumEvidence()
			row.Remaining = "Source enum declarations, unscoped enum semantics, arbitrary enum/header discovery, native comparison overload contracts, retained enum references and public enum ABI."
		}
		if row.ID == "header-discovery" {
			row.Status = syntaxPartial
			row.CurrentScope = cppHeaderDiscoveryScope + cppClassDiscoveryScope + cppNativeScalarScope + cppEnumDiscoveryScope + cppEnumOperationsScope + cppNativeOwnerResultsScope + cppNativeObjectArgumentsScope + cppNativeConsumingArgumentsScope + cppNativeNestedClassesScope + cppNativeOperatorsScope + cppNativeFreeOperatorsScope
			row.Implementation = []string{"internal/cppbindings/discovery_clang.go", "internal/cppbindings/discovery_ast.go", "internal/cppbindings/discovery_classes.go", "internal/cppbindings/discovery_queries.go", "internal/cppbindings/discovery_types.go", "internal/cppbindings/discovery_generate.go", "tools/pomeranian-bindings/main.go"}
			row.Evidence = cppHeaderDiscoveryEvidence()
			row.Evidence = append(row.Evidence, cppClassDiscoveryEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeScalarEvidence()...)
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_enums.go")
			row.Evidence = append(row.Evidence, cppEnumDiscoveryEvidence()...)
			row.Evidence = append(row.Evidence, cppEnumOperationsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeOwnerResultsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeObjectArgumentsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeConsumingArgumentsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeNestedClassesEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeOperatorsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeFreeOperatorsEvidence()...)
			row.Implementation = append(row.Implementation, "kir/native_free_operators.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_operators.go", "kir/native_operator_names.go")
			row.Implementation = append(row.Implementation, "internal/cppbindings/discovery_owner_results.go", "internal/cppbindings/discovery_object_arguments.go", "internal/cppbindings/discovery_aliases.go", "internal/cppbindings/discovery_member_lookup.go")
			row.Remaining = "General headers, class layouts/inheritance/templates, pointers, computed exception specifications, mixed-linkage headers and reusable verified ownership/effect metadata."
		}
		if row.ID == "operator-overloads" {
			row.Status = syntaxPartial
			row.CurrentScope = cppClassOperatorsScope + cppNativeOperatorsScope + cppNativeFreeOperatorsScope
			row.Implementation = []string{"frontend/cpp/class_operators.cpp", "frontend/cpp/class_operators.hpp", "frontend/cpp/classes.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp"}
			row.Evidence = append(cppClassOperatorsEvidence(), cppNativeOperatorsEvidence()...)
			row.Evidence = append(row.Evidence, cppNativeFreeOperatorsEvidence()...)
			row.Implementation = append(row.Implementation, "kir/native_free_operators.go")
			row.Implementation = append(row.Implementation, "kir/native_operator_names.go", "kir/native_object_contracts.go", "internal/cppbindings/discovery_operators.go")
			row.Remaining = "Native infix/ADL/hidden-friend and enum-only operators, general conversions/ranking/reference results, automatic operator-template discovery, public source operator ABI and broader source operator declarations/signatures."
		}
		if row.ID == "namespaces" {
			row.Status = syntaxPartial
			row.CurrentScope = cppNamespaceDeclarationsScope
			row.Implementation = []string{"frontend/cpp/namespace_declarations.cpp", "frontend/cpp/namespace_declarations.hpp", "frontend/cpp/source_module_bindings.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/syntax.hpp", "frontend/cpp/constant_extents.cpp", "frontend/cpp/constant_extents.hpp", "frontend/cpp/namespace_lookup.cpp", "frontend/cpp/namespace_lookup.hpp", "frontend/cpp/namespace_aliases.cpp", "frontend/cpp/namespace_aliases.hpp", "frontend/cpp/namespace_data_tokens.cpp", "frontend/cpp/namespace_data_tokens.hpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/local_type_aliases.cpp"}
			row.Evidence = cppNamespaceDeclarationsEvidence()
			row.Remaining = "Namespace-local classes/imports, recursive alias member views, using declarations, namespace exports/objects, extension methods and direct public native namespace ABI."
		}
		if row.ID == "modules" {
			row.Remaining = "General resource/reference/source-class aliases, generic alias contracts, runtime namespace objects/computed access/shadowing, arbitrary default expressions/classes, public native templates/overload interfaces and package/initialization models; source type publication is not native public type ABI."
		}
		report.Rows = append(report.Rows, row)
	}
	if err := validateCPPSurface(root, report.Rows); err != nil {
		return report, err
	}
	report.Fingerprint = cppSurfaceFingerprint(report.Rows)
	for _, layer := range []string{"low-level", "high-level"} {
		s := cppSurfaceSummary{Layer: layer}
		for _, row := range report.Rows {
			if row.Layer != layer {
				continue
			}
			switch row.Status {
			case syntaxSupported:
				s.Supported++
			case syntaxPartial:
				s.Partial++
			case syntaxUnsupported:
				s.Unsupported++
			}
		}
		report.Summary = append(report.Summary, s)
	}
	return report, nil
}

// Show a directly relevant test first instead of a broad parent's first test
// (for example trailing commas cannot demonstrate overload resolution).
func cppSurfaceEvidence(id string, inherited []backendEvidence) []backendEvidence {
	preferred := map[string]backendEvidence{
		"functions":           {"internal/cppfrontendtest/calls_test.go", "TestCPPFrontendCallsDifferential"},
		"overloads":           {"internal/cppfrontendtest/function_overloads_test.go", "TestCPPFrontendFunctionOverloadsDifferential"},
		"lambda-environments": {"internal/cppfrontendtest/immediate_captures_test.go", "TestCPPFrontendImmediateCapturesDifferential"},
		"classes":             {"internal/cppfrontendtest/classes_test.go", "TestCPPFrontendClassesDifferential"},
		"array-algorithms":    {"internal/cppfrontendtest/array_algorithms_test.go", "TestCPPFrontendArrayAlgorithmsDifferential"},
		"compile-time":        {"internal/cppfrontendtest/constant_expressions_test.go", "TestCPPFrontendConstantExpressionsDifferential"},
	}
	first, ok := preferred[id]
	if !ok {
		return inherited
	}
	evidence := []backendEvidence{first}
	for _, e := range inherited {
		if e != first {
			evidence = append(evidence, e)
		}
	}
	return evidence
}

func validateCPPSurface(root string, rows []cppSurfaceRow) error {
	var validation []backendCapability
	for _, row := range rows {
		if (row.Layer != "low-level" && row.Layer != "high-level") || strings.TrimSpace(row.CPP) == "" || strings.TrimSpace(row.Source) == "" || strings.TrimSpace(row.Acceptance) == "" {
			return fmt.Errorf("invalid surface mapping: %s", row.ID)
		}
		for _, e := range row.Evidence {
			if !strings.HasPrefix(e.Path, "internal/cppfrontendtest/") {
				return fmt.Errorf("surface mapping requires independent source evidence: %s", row.ID)
			}
		}
		validation = append(validation, backendCapability{ID: row.ID, Goal: row.Acceptance, Status: row.Status, Scope: row.CurrentScope, Remaining: row.Remaining, SourceStatus: syntaxUnsupported, Implementation: row.Implementation, Evidence: row.Evidence})
	}
	return validateBackendCatalog(root, validation)
}

func cppSurfaceFingerprint(rows []cppSurfaceRow) string {
	var goals [][5]string
	for _, row := range rows {
		goals = append(goals, [5]string{row.ID, row.Layer, row.CPP, row.Source, row.Acceptance})
	}
	data, _ := json.Marshal(goals)
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func formatCPPSurface(format string, report cppSurfaceReport) ([]byte, error) {
	if format == "json" {
		return json.MarshalIndent(report, "", "  ")
	}
	if format != "markdown" {
		return nil, fmt.Errorf("unsupported surface format: %s", format)
	}
	var out strings.Builder
	out.WriteString("# C++ and Pomeranian surface correspondence\n\n")
	fmt.Fprintf(&out, "Catalog version: **%d**. Generated by `go run -buildvcs=false ./tools/coverage-report -surface-only`; add `-format=json` for full scope, implementation and evidence records.\n\n", report.Version)
	out.WriteString("C++ is the semantic foundation. The Pomeranian column describes TS-like static syntax or managed APIs, not TypeScript compatibility. Low-level rows target preservation of native distinctions; high-level rows target automatic storage/lifetime management and usable safe interfaces. `Not specified` is pending design, not accepted syntax.\n\n")
	out.WriteString("This is an initial **selected implementation work list**, not a complete C++ grammar/standard-library inventory. Missing C++ families are not implicitly supported. A source mapping alone does not establish one-to-one native equivalence; partial rows retain their stated limits and the detailed existing plan scope.\n\n")
	out.WriteString("## Compatibility requirements not adopted\n\n")
	for _, excluded := range report.Excluded {
		fmt.Fprintf(&out, "- %s.\n", excluded)
	}
	out.WriteString("\nThese are not a blanket exclusion of TS-like syntax or useful typed APIs. Individual static syntax and API additions are evaluated against the C++ foundation and automatic-management policy.\n\n## Not yet exhaustively enumerated\n\n")
	for _, scope := range report.Unenumerated {
		fmt.Fprintf(&out, "- %s.\n", scope)
	}
	out.WriteString("\nThis is an inventory limit, not an abandoned capability: seamless C/C++ interop remains a language goal. Native header discovery has a bounded free-function slice below; general headers/classes/templates remain pending.\n")
	out.WriteString("\n## Progress accounting\n\n")
	out.WriteString("Two independent inventories are shown below. The original source capability plan covers broad first-use goals; the native correspondence inventory separates C++ families and managed APIs in more detail. Their denominators and acceptance goals differ. Completing first-use reach in the source plan does not complete first-use reach in the low-level correspondence rows.\n\n")
	out.WriteString("| Inventory | Usable scope / its own total | Closed goals | Partial goals | Pending goals |\n| --- | ---: | ---: | ---: | ---: |\n")
	p := report.SourcePlan
	fmt.Fprintf(&out, "| [Original source capability plan](cpp-source-progress.md), version %d | %d / %d | %d | %d | %d |\n", p.CatalogVersion, p.Usable, p.Total, p.Supported, p.Partial, p.Pending)
	for _, s := range report.Summary {
		total := s.Supported + s.Partial + s.Unsupported
		fmt.Fprintf(&out, "| Selected C++ correspondence: %s, version %d | %d / %d | %d | %d | %d |\n", s.Layer, report.Version, s.Supported+s.Partial, total, s.Supported, s.Partial, s.Unsupported)
	}
	out.WriteString("\nThese are separate work lists, not a historical before/after comparison. The detailed low-level inventory has pending families even after every original source-plan goal has a usable subset. A managed Ref does not implement general C++ reference categories, and an imported class wrapper does not implement source inheritance.\n\n")
	out.WriteString("`supported` closes only the explicit row acceptance goal; `partial` has an executable source-to-C++ subset; `unsupported` has no accepted independent-source slice for that row. References are checked for existing implementation files and Go test declarations; collecting this report does not execute those tests or assert a new pass. See [executed verification](kenbi-compiler-verification.md).\n\n")
	out.WriteString("Rows have unequal scope and effort. Do not average or sum them into overall completion, C++ syntax coverage or API-size-weighted progress. The old mixed 48-goal report remains separate. Break a large partial row into versioned, testable acceptance milestones before reporting a percentage within it; do not assign an invented fractional score to `partial`. Four completed float-classification rows are four bounded binary32/binary64 APIs, not all of `<cmath>`.\n\n")
	if previous := report.PreviousCatalog; previous != nil {
		fmt.Fprintf(&out, "Previous correspondence catalog: version %d, %d rows, goal fingerprint `%s`. Version 4 specifies the namespace-declaration spelling and adds its first usable scope; row IDs, acceptance goals and layer totals are retained.\n\n", previous.Version, previous.Total, previous.Fingerprint)
		for _, before := range previous.Summary {
			for _, after := range report.Summary {
				if before.Layer != after.Layer {
					continue
				}
				fmt.Fprintf(&out, "%s first-use comparison: %d / %d previously; %d / %d currently. These counts belong to the correspondence inventory.\n\n", after.Layer, before.Supported+before.Partial, before.Supported+before.Partial+before.Unsupported, after.Supported+after.Partial, after.Supported+after.Partial+after.Unsupported)
			}
		}
	}
	fmt.Fprintf(&out, "Goal fingerprint: `%s`. Preserve IDs/acceptance goals within version %d. Additions or goal changes require a new catalog version and comparison baseline, not a silent denominator change.\n", report.Fingerprint, report.Version)
	for _, layer := range []string{"low-level", "high-level"} {
		fmt.Fprintf(&out, "\n## %s\n\n", layer)
		out.WriteString("| ID / C++ counterpart | Pomeranian expression | Status | Remaining / limits | Evidence |\n| --- | --- | --- | --- | --- |\n")
		for _, row := range report.Rows {
			if row.Layer != layer {
				continue
			}
			evidence := "Pending"
			if len(row.Evidence) > 0 {
				e := row.Evidence[0]
				evidence = fmt.Sprintf("[%s](../%s)", e.Test, e.Path)
			}
			remaining := row.Remaining
			if remaining == "" {
				remaining = "Closed for: " + row.Acceptance
			}
			fmt.Fprintf(&out, "| `%s`: %s | `%s` | %s | %s | %s |\n", row.ID, surfaceCell(row.CPP), surfaceCell(row.Source), row.Status, surfaceCell(remaining), evidence)
		}
	}
	out.WriteString("\nDetailed current scopes remain in [source progress](cpp-source-progress.md), referenced by `existingPlanGoal` in JSON. Automatic management follows [the memory policy](memory-management.md); low-level operations are not permission to bypass Kenbi checks.\n")
	return []byte(out.String()), nil
}

func surfaceCell(s string) string {
	return strings.NewReplacer("|", "\\|", "\n", " ", "`", "'").Replace(s)
}
