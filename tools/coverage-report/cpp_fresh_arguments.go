package main

const cppFreshArgumentsScope = " Owning instance calls materialize complete fresh owner arguments before borrowing the stable receiver. Box/owning-array/record construction, factories and selected owners preserve inferred borrow, mutable-borrow or consume modes; bounded and native owners retain their checked resource contracts. Owner locals remain mutable for exclusive borrows and move only for consuming parameters; returned owners remain live. Defaults can receive materialized owners through existing retained-receiver adapters. Direct owning-array field replacement also uses prepared whole-owner move assignment. Named owners, partial owner-field moves, raw reference/shared/task/channel arguments and unstaged enclosing conflicts keep their separate rules; receiver consumption during argument evaluation and live references still reject."

func cppFreshArgumentsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/fresh_arguments_00_preflight_test.go", "TestCPPFrontendFreshArgumentsPreflight"},
		{"internal/cppfrontendtest/fresh_arguments_00_preflight_test.go", "TestCPPFrontendFreshArgumentsContracts"},
		{"internal/cppfrontendtest/fresh_arguments_test.go", "TestCPPFrontendFreshArguments"},
		{"internal/cppfrontendtest/fresh_arguments_allocations_test.go", "TestCPPFrontendFreshArgumentsAllocations"},
		{"internal/cppfrontendtest/fresh_arguments_validation_test.go", "TestCPPFrontendFreshArgumentsShapes"},
		{"internal/cppfrontendtest/fresh_arguments_validation_test.go", "TestCPPFrontendFreshArgumentsResources"},
		{"internal/cppfrontendtest/fresh_arguments_validation_test.go", "TestCPPFrontendFreshArgumentsRejections"},
		{"internal/cppfrontendtest/fresh_arguments_validation_test.go", "TestCPPFrontendFreshArgumentsCompilerMemory"},
	}
}
func connectCPPSourceFreshArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership", "direct-functions", "methods":
		default:
			continue
		}
		rows[i].Scope += cppFreshArgumentsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_method_calls.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppFreshArgumentsEvidence()...)
	}
}
