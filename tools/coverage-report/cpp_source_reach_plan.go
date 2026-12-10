package main

import (
	"fmt"
	"strings"
)

// This queue schedules usable source connections, not completed goals. Planning
// metadata must never contribute implementation or test-evidence credit.
type cppSourceReachStep struct {
	ID       string       `json:"id"`
	Wave     int          `json:"wave"`
	FirstUse string       `json:"firstUsableScope"`
	Status   syntaxStatus `json:"status"`
}

func cppSourceReachPlan() []cppSourceReachStep {
	return []cppSourceReachStep{
		{ID: "floating-point", Wave: 1, FirstUse: "Typed float32/float64 literals, parameters/results, arithmetic and comparisons, with explicit rounding and non-finite-value rules."},
		{ID: "slices", Wave: 1, FirstUse: "An automatically owned variable-length array with construction, length, checked indexing, updates and append; view/alias rules remain explicit."},
		{ID: "maps", Wave: 1, FirstUse: "An owned string-to-integer map with construction, lookup including absence, insert/update and deletion; no accidental iteration-order guarantee."},
		{ID: "source-module-imports", Wave: 1, FirstUse: "Named imports from another source file with checked exports, symbol linkage and deterministic dependency/cycle diagnostics."},
		{ID: "standard-library", Wave: 1, FirstUse: "A small documented console/text or numeric utility module imported and executed from source, with independent behavior tests."},
		{ID: "multiple-results", Wave: 1, FirstUse: "Typed tuple results and destructuring at a call site, preserving one evaluation and result order."},
		{ID: "variadics", Wave: 1, FirstUse: "Homogeneous rest parameters and spread calls with zero or several arguments and specified evaluation order."},
		{ID: "portable-generics", Wave: 1, FirstUse: "A source generic value function with explicit type arguments, inferred scalar/fixed/dynamic-array element types and checked concrete instantiations; unsupported constraints are diagnosed."},
		{ID: "automatic-ownership", Wave: 2, FirstUse: "An actual resource owner with automatic release through calls, return and aggregate storage; copies/transfers have an explicit safe policy."},
		{ID: "borrowing-aliases", Wave: 2, FirstUse: "Call-scoped read and mutable borrows with rejected conflicting aliases and escapes; no user-managed release."},
		{ID: "pointers-nullability", Wave: 2, FirstUse: "An optional safe reference with presence checks and checked dereference, preserving reference identity and owner lifetime."},
		{ID: "cpp-foreign-objects", Wave: 2, FirstUse: "One catalog-described native class can be constructed, used through methods and automatically destroyed under explicit owner/borrow contracts."},
		{ID: "cpp-verified-contracts", Wave: 2, FirstUse: "A source import annotation reaches Koichiro verification and gates an actual foreign operation; invalid or missing required contracts are rejected."},
		{ID: "cpp-bounded-memory", Wave: 2, FirstUse: "A build-configured resource capacity is enforced on a source allocation path with controlled failure and automatic cleanup."},
		{ID: "exceptions-panic", Wave: 2, FirstUse: "Typed source throw/catch with normal handled failure, ownership cleanup and a defined native boundary policy; intentional process crashes are not tests."},
		{ID: "deferred-cleanup", Wave: 2, FirstUse: "Scope-exit deferred calls capture arguments once, execute in reverse order and clean up on return and handled unwinding."},
		{ID: "interfaces", Wave: 3, FirstUse: "A checked interface with two concrete implementations and an actual method call through the interface value."},
		{ID: "tasks-concurrency", Wave: 3, FirstUse: "Start and join tasks with safe value transfer and synchronization, tested without relying on scheduling order."},
		{ID: "channels-select", Wave: 3, FirstUse: "A typed channel can send, receive and close with defined closure behavior; select remains an explicit remaining subfeature."},
		{ID: "shared-weak-references", Wave: 3, FirstUse: "Automatic shared owners and weak observations with checked expired access and an explicit cycle policy."},
		{ID: "complex-values", Wave: 3, FirstUse: "Typed complex construction, component access, arithmetic and function calls with documented floating-point behavior."},
	}
}

func collectCPPSourceReachPlan(p backendTargetProgress) ([]cppSourceReachStep, error) {
	status := make(map[string]syntaxStatus, len(p.Capabilities))
	for _, row := range p.Capabilities {
		status[row.ID] = row.Status
	}
	steps := cppSourceReachPlan()
	seen := make(map[string]bool, len(steps))
	previousWave := 1
	for i := range steps {
		step := &steps[i]
		current, ok := status[step.ID]
		if !ok || seen[step.ID] || step.FirstUse == "" || step.Wave < previousWave || step.Wave > 3 {
			return nil, fmt.Errorf("invalid source reach plan entry %q", step.ID)
		}
		seen[step.ID] = true
		previousWave = step.Wave
		step.Status = current
	}
	for _, row := range p.Capabilities {
		if row.Status == syntaxUnsupported && !seen[row.ID] {
			return nil, fmt.Errorf("pending source goal %q has no reach plan", row.ID)
		}
	}
	return steps, nil
}

func formatCPPSourceReachPlan(steps []cppSourceReachStep) string {
	var out strings.Builder
	out.WriteString("## Breadth-first implementation order\n\n")
	out.WriteString("Reach 100% of the unchanged 48-goal checklist before systematically completing existing partial goals. Start with common programming needs (wave 1), then resource/native integration and error cleanup (wave 2), then the remaining abstraction, concurrency and specialized numeric goals (wave 3). This is a planning order, not a measured popularity ranking or delivery-date estimate. Required dependencies, correctness fixes and safety work can run ahead of their wave. Already reached goals remain maintained.\n\n")
	out.WriteString("A first usable scope must work end-to-end from source through checked KIR to native execution, with specified semantics, rejection of unsupported cases and executed evidence. Parser-only acceptance or backend-only support earns no reach credit. Compare native behavior with independent handwritten C++, run Koichiro before C++ compilation, and use relevant ASan/UBSan, LSan and Valgrind checks. Batch related implementations and focused regressions, then run broader regressions at integration boundaries.\n\n")
	out.WriteString("The queue below retains its IDs after implementation; status comes from the evidence catalog, not from this plan. Its first-use descriptions are planned acceptance targets, not currently supported features. All remaining goals, including less common ones, must have a usable connection to claim 100% reach. That would still not mean full C++ compatibility or 100% complete coverage.\n\n")
	out.WriteString("| Wave | Goal | Current status | Planned first usable scope |\n| ---: | --- | --- | --- |\n")
	for _, step := range steps {
		fmt.Fprintf(&out, "| %d | `%s` | %s | %s |\n", step.Wave, step.ID, step.Status, step.FirstUse)
	}
	out.WriteString("\n")
	return out.String()
}
