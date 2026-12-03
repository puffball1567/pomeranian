package main

const cppSourceErrorScope = "Hosted typed int64 throw/try/catch with direct, transitive and recursive propagation through private void functions taking copied scalars. Escaping effects are inferred by the C++ frontend and independently rechecked in KIR, including cycles and handler rethrows. Only escaping functions/call-staging lambdas lose noexcept; handled scalar C++/C APIs remain nonthrowing. Scope-local automatic Box/native owners unwind before the handler; outer owner consumption/rebinding is conservatively rejected. Nested handlers, scalar loop/switch exits, module imports/catch shadowing and private native exports execute against handwritten Go error/status results and native lifetime counters."
const cppSourceErrorRemaining = "General error types, escaping errors from value-returning functions or resource-bearing parameters, throwing callback/generic signatures, finally and panic/recover policy, exceptional outer-owner joins, native C++ exception translation, task-worker propagation and freestanding/real-time exception allocation bounds. Scalar nonthrowing scope-exit defer has its own partial goal. Runtime traps and native/allocator exceptions are not caught as source errors. All unhandled executable/native-export boundaries are rejected rather than intentionally crashed."

func cppSourceErrorEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/source_errors_test.go", "TestCPPFrontendSourceErrorsDifferential"},
		{"internal/cppfrontendtest/source_errors_test.go", "TestCPPFrontendSourceErrorsScalarExtrema"},
		{"internal/cppfrontendtest/source_errors_control_test.go", "TestCPPFrontendSourceErrorsControlFlow"},
		{"internal/cppfrontendtest/source_errors_integration_test.go", "TestCPPFrontendSourceErrorsModules"},
		{"internal/cppfrontendtest/source_errors_integration_test.go", "TestCPPFrontendSourceErrorsLibrary"},
		{"internal/cppfrontendtest/source_errors_integration_test.go", "TestCPPFrontendSourceErrorsNativeCleanup"},
		{"internal/cppfrontendtest/source_errors_validation_test.go", "TestCPPFrontendSourceErrorsRejections"},
		{"internal/cppfrontendtest/source_errors_validation_test.go", "TestCPPFrontendSourceErrorsCompilerMemory"},
	}
}
func connectCPPBackendSourceErrors(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "exceptions-panic" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
			rows[i].Scope, rows[i].Remaining = cppSourceErrorScope, "Retained Kinmokusei bridge error conversion; "+cppSourceErrorRemaining
			rows[i].Implementation = []string{"kir/source_errors.go", "kir/source_errors_emit.go", "kir/ir.go", "kir/control_flow.go", "kir/ownership_validate.go", "kir/call_arguments_cpp.go", "kir/emit_cpp_statement.go", "kir/emit_cpp.go"}
			rows[i].Evidence = append([]backendEvidence{{"kir/source_errors_test.go", "TestSourceErrorsValidationAndEmission"}, {"kir/source_errors_test.go", "TestSourceErrorsRejections"}}, cppSourceErrorEvidence()...)
		}
	}
}
func connectCPPSourceSourceErrors(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "exceptions-panic" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
			rows[i].Scope, rows[i].Remaining = cppSourceErrorScope, cppSourceErrorRemaining
			rows[i].Implementation = []string{"frontend/cpp/source_errors.cpp", "frontend/cpp/source_errors.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp", "frontend/cpp/control_flow.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/source_module_bindings.cpp", "frontend/cpp/syntax.hpp"}
			rows[i].Evidence = cppSourceErrorEvidence()
		}
	}
}
