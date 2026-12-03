package main

const cppNativeOwnerResultsScope = " Native factory functions/static methods and instance methods return exact native class values into inline automatic owners. Concrete/templated explicit factory catalogs, const/mutable/rvalue receiver results, cross-class results, inferred consuming forwarding, independent native clones and replacement compose with the existing source pipeline. Direct prvalue member initialization preserves C++17 result elision without a heap box, erased callable or extra result move. Clang discovery recognizes complete ordinary class results, native aliases and selected external class declarations, while retaining reviewed nonescape/stateful/nothrow contracts. Native reference/pointer results, native exceptions, class-template discovery and public owner ABI remain separate work."

func cppNativeOwnerResultsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_owner_results_test.go", "TestCPPFrontendNativeOwnerResults"},
		{"internal/cppfrontendtest/native_owner_results_validation_test.go", "TestCPPFrontendNativeOwnerResultRejections"},
		{"internal/cppfrontendtest/native_owner_results_validation_test.go", "TestCPPFrontendNativeOwnerResultDiscovery"},
		{"internal/cppfrontendtest/native_owner_results_validation_test.go", "TestCPPFrontendNativeOwnerResultSignatureGuards"},
		{"internal/cppfrontendtest/native_owner_results_composition_test.go", "TestCPPFrontendNativeOwnerResultCompositions"},
		{"internal/cppfrontendtest/native_owner_results_composition_test.go", "TestCPPFrontendNativeOwnerResultCLI"},
		{"internal/cppfrontendtest/native_owner_results_allocations_test.go", "TestCPPFrontendNativeOwnerResultElision"},
	}
}
func connectCPPSourceNativeOwnerResults(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "returns", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppNativeOwnerResultsScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeOwnerResultsEvidence()...)
	}
}
