package main

// This independent versioned workstream preserves the completed array plan.
func cppFunctionMilestones() []backendCapability {
	specs := []struct{ id, goal, file, test, impl string }{
		{"function-references", "Capture-free named function references and typed local storage.", "function_values_test.go", "TestCPPFrontendFunctionValuesDifferential", "function_types.cpp"},
		{"function-callbacks", "Typed callback parameters/results, defaults and array/void signatures.", "function_values_test.go", "TestCPPFrontendFunctionArrayCallbacks", "check.cpp"},
		{"function-postfix-calls", "Computed and returned callable expressions with chained invocation.", "callable_expressions_test.go", "TestCPPFrontendCallableExpressionsDifferential", "parser.cpp"},
		{"function-arrays", "Fixed callable arrays with indexed calls, copies, writes, destructuring and iteration.", "callable_expressions_test.go", "TestCPPFrontendCallableArrayComposition", "arrays.cpp"},
		{"function-selection", "Lazy conditional selection between identical concrete function signatures.", "callable_expressions_test.go", "TestCPPFrontendCallableExpressionsDifferential", "check.cpp"},
		{"function-aliases", "Reusable function-signature aliases with checked forward resolution.", "function_aliases_test.go", "TestCPPFrontendFunctionAliasesDifferential", "type_aliases.cpp"},
		{"function-nullability", "Explicit nullable callable values, checks and guarded invocation.", "nullable_functions_test.go", "TestCPPFrontendNullableFunctionsDifferential", "check.cpp"},
		{"function-captures", "Local functions with checked captured-value lifetime and invocation.", "", "", ""},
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
		if s.id == "function-captures" {
			r.Status, r.SourceStatus = syntaxPartial, syntaxPartial
			r.Scope = "Immediate arrows, scope-bound const callables and synchronous copy-value fixed/dynamic array callbacks capture initialized const scalar, string, record, array and function-pointer values as immutable parameters. Nested bound-callable captures preserve targets and defaults, deduplicate saved variables and use at most 64 captured value parameters per lifted function."
			r.Scope += cppBorrowedOwnerCapturesScope
			r.Scope += cppCapturedCallSnapshotsScope
			r.Scope += cppBorrowedArrayCallbacksScope
			r.Scope += cppBorrowedSortScope
			r.Scope += cppBorrowedCallbackInferenceScope
			r.Scope += cppMethodOverloadInferenceScope
			r.Remaining = "Returned/escaping closures, ordinary callback-parameter transport and general mutable-variable/shared captures and general environment lifetime management; scope-bound const aliases retain the original nonescaping environment."
			r.Implementation = []string{"frontend/cpp/capture_lower.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/bound_methods.cpp"}
			r.Evidence = []backendEvidence{{"internal/cppfrontendtest/immediate_captures_test.go", "TestCPPFrontendImmediateCapturesDifferential"}}
			r.Evidence = append(r.Evidence, backendEvidence{"internal/cppfrontendtest/bound_captures_test.go", "TestCPPFrontendBoundCapturesDifferential"})
			r.Evidence = append(r.Evidence, backendEvidence{"internal/cppfrontendtest/nested_callables_test.go", "TestCPPFrontendNestedCallablesDifferential"})
			r.Evidence = append(r.Evidence, cppBorrowedOwnerCapturesEvidence()...)
			r.Evidence = append(r.Evidence, cppCapturedCallSnapshotsEvidence()...)
			r.Evidence = append(r.Evidence, cppBorrowedArrayCallbacksEvidence()...)
			r.Evidence = append(r.Evidence, cppBorrowedSortEvidence()...)
			r.Evidence = append(r.Evidence, cppBorrowedCallbackInferenceEvidence()...)
			r.Evidence = append(r.Evidence, cppMethodOverloadInferenceEvidence()...)
		}
		rows = append(rows, r)
	}
	return rows
}
