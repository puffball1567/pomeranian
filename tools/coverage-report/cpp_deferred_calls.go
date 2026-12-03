package main

const cppDeferredScope = "Lexical scope-exit defer of known nonthrowing direct void functions, including concretely instantiated generics with independent integer/boolean/float/complex/string, fixed/dynamic-array, recursive Map, capture-free callable and copyable record/value-class snapshots, including bounded generic callers. Recursive frontend and KIR checks reject capabilities hidden in aggregate or callable signatures. Explicit arguments are evaluated once at registration in left-to-right order and stored by value; omitted defaults keep ordinary function-entry semantics. Staged snapshots move into inline, noncopyable guards without an extra capture copy; later source mutations cannot change retained values. Guards invoke calls in reverse registration order on normal scope exit, return, loop jumps and handled source-error unwinding. Twelve scalar/string families across 96 inputs compare complete retained values/bytes and float bits to handwritten Go; temporary aggregate arguments, class copies, effects, modules and private scalar C++/C exports compose. Snapshot reads do not prolong owner borrows. Generic registration checks arity/constraints before substituting the capture signature; read-borrowed generic parameters refer only to guard-owned snapshots during invocation."
const cppDeferredRemaining = "Resource/reference/capability and escaping bound-callable captures, indirect cleanup calls, generic captures without a universal copy proof and consuming/mutable-borrow cleanup parameters, throwing cleanup and arbitrary blocks, cancellation, finally and panic/recover policy, and connection to the separately audited freestanding profile. Lexical scope-exit is deliberately not Go's function-exit defer semantics. String/vector snapshot copies and deferred code may allocate or take unbounded time; inline guard storage adds no separate heap allocation but does not establish whole-program real-time bounds. Traps/process termination do not unwind. Verified external contracts remain a separate pending goal."

func cppDeferredEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/deferred_calls_test.go", "TestCPPFrontendDeferredCallsDifferential"},
		{"internal/cppfrontendtest/deferred_calls_integration_test.go", "TestCPPFrontendDeferredCallsScalarWidths"},
		{"internal/cppfrontendtest/deferred_calls_integration_test.go", "TestCPPFrontendDeferredCallsModules"},
		{"internal/cppfrontendtest/deferred_calls_integration_test.go", "TestCPPFrontendDeferredCallsLibrary"},
		{"internal/cppfrontendtest/deferred_calls_validation_test.go", "TestCPPFrontendDeferredCallsRejections"},
		{"internal/cppfrontendtest/deferred_calls_validation_test.go", "TestCPPFrontendDeferredCallsCompilerMemory"},
		{"internal/cppfrontendtest/deferred_values_test.go", "TestCPPFrontendDeferredValues"},
		{"internal/cppfrontendtest/deferred_generics_test.go", "TestCPPFrontendDeferredGenerics"},
	}
}
func connectCPPBackendDeferredCalls(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "deferred-cleanup" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
			rows[i].Scope, rows[i].Remaining = cppDeferredScope, cppDeferredRemaining
			rows[i].Implementation = []string{"kir/deferred_calls.go", "kir/deferred_snapshots.go", "kir/deferred_calls_emit.go", "kir/validate_statements.go", "kir/ownership_validate.go", "kir/emit_cpp_statement.go", "kir/emit_cpp.go", "kir/validate.go"}
			rows[i].Evidence = append([]backendEvidence{{"kir/deferred_calls_test.go", "TestDeferredCallsValidationAndEmission"}, {"kir/deferred_calls_test.go", "TestDeferredCallsRejections"}}, cppDeferredEvidence()...)
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/deferred_calls_integration_test.go", "TestCPPFrontendDeferredCallsContextualConstants"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/deferred_snapshots_test.go", "TestDeferredValueSnapshots"}, backendEvidence{"kir/deferred_snapshots_test.go", "TestDeferredSnapshotCapabilities"}, backendEvidence{"kir/deferred_generics_test.go", "TestDeferredGenericInstantiation"}, backendEvidence{"kir/deferred_generics_test.go", "TestDeferredGenericRejections"})
		}
	}
}
func connectCPPSourceDeferredCalls(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "deferred-cleanup" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
			rows[i].Scope, rows[i].Remaining = cppDeferredScope, cppDeferredRemaining
			rows[i].Implementation = []string{"frontend/cpp/deferred_calls.cpp", "frontend/cpp/deferred_calls.hpp", "frontend/cpp/deferred_snapshots.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/type_aliases.cpp"}
			rows[i].Evidence = cppDeferredEvidence()
		}
	}
}
