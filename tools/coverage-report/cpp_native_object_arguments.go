package main

const cppNativeObjectArgumentsScope = " Native class arguments preserve const T&/T& identity in free/static functions, constructors, factories and member calls. Explicit reference modes infer read-only/exclusive borrowing through source helpers; class wrappers are unwrapped by reference without a copy, move or heap box. Shared read-only identity checks work; readonly mutation, use after movement and conflicting aliases reject. Clang discovery preserves lexical scope for class/reference/const aliases. volatile arguments, general source references, pointer arithmetic and reference results remain separate work."

func cppNativeObjectArgumentsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_object_arguments_test.go", "TestCPPFrontendNativeObjectArguments"},
		{"internal/cppfrontendtest/native_object_arguments_validation_test.go", "TestCPPFrontendNativeObjectArgumentRejections"},
		{"internal/cppfrontendtest/native_object_arguments_validation_test.go", "TestCPPFrontendNativeObjectArgumentDiscovery"},
		{"internal/cppfrontendtest/native_object_arguments_validation_test.go", "TestCPPFrontendNativeObjectArgumentSignatureGuards"},
		{"internal/cppfrontendtest/native_object_arguments_composition_test.go", "TestCPPFrontendNativeObjectArgumentCompositions"},
		{"internal/cppfrontendtest/native_object_arguments_composition_test.go", "TestCPPFrontendNativeObjectArgumentCLI"},
		{"internal/cppfrontendtest/native_object_arguments_allocations_test.go", "TestCPPFrontendNativeObjectArgumentAllocations"},
	}
}
func connectCPPSourceNativeObjectArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeObjectArgumentsScope
		rows[i].Evidence = append(rows[i].Evidence, cppNativeObjectArgumentsEvidence()...)
	}
}
