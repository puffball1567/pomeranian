package main

const cppInterfaceScope = "Named structural value interfaces with typed method and data fields lower to canonical records and capture-free function values. A checked parameter actually dispatches to either of two stored implementations; copies, method replacement, aliases, nested fields, fixed arrays, direct parameters/results, void and higher-order signatures compose without a dedicated heap allocation or reference count. Function imports transport matching private shapes across source modules; scalar C++/C exports can hide private interface dispatch and native C++ clients can exchange interface records through existing public callback/record adapters. Handwritten Go interface results, compiler rejection/limits and native automatic resource cleanup are tested."
const cppInterfaceRemaining = "Nominal/virtual interface inheritance, class implements and automatic receiver/state adaptation, generic interfaces/methods, overloads, readonly/optional modifiers, shape projection/subtyping, declaration merging, escaping captures, imported interface names, type assertions/type sets, C ABI interface records and public record-bearing callback signatures. Method fields retain existing nullable function-value semantics, not a non-null guarantee; native C++ value APIs require a compatible toolchain, not arbitrary virtual-class ABI."

func cppInterfaceSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/interfaces_test.go", "TestCPPFrontendInterfacesDifferential"},
		{"internal/cppfrontendtest/interfaces_test.go", "TestCPPFrontendInterfaceSignatures"},
		{"internal/cppfrontendtest/interfaces_integration_test.go", "TestCPPFrontendInterfacesModules"},
		{"internal/cppfrontendtest/interfaces_integration_test.go", "TestCPPFrontendInterfacesLibrary"},
		{"internal/cppfrontendtest/interfaces_memory_test.go", "TestCPPFrontendInterfacesResourceCleanup"},
		{"internal/cppfrontendtest/interfaces_validation_test.go", "TestCPPFrontendInterfaceRejections"},
		{"internal/cppfrontendtest/interfaces_validation_test.go", "TestCPPFrontendInterfaceLimits"},
		{"internal/cppfrontendtest/interfaces_validation_test.go", "TestCPPFrontendInterfacesCompilerMemory"},
	}
}

func connectCPPBackendInterfaces(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "interfaces" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
		rows[i].Scope = cppInterfaceScope
		rows[i].Remaining = "Retained Kinmokusei bridge interface conversion; " + cppInterfaceRemaining
		rows[i].Implementation = []string{"kir/record.go", "kir/record_validate.go", "kir/record_emit.go", "kir/function_value.go", "kir/function_value_emit.go", "kir/validate_expression.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/interface_values_test.go", "TestStructuralInterfaceRepresentation"}}, cppInterfaceSourceEvidence()...)
	}
}

func connectCPPSourceInterfaces(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "interfaces" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope, rows[i].Remaining = cppInterfaceScope, cppInterfaceRemaining
		rows[i].Implementation = []string{"frontend/cpp/interfaces.cpp", "frontend/cpp/interfaces.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/records.cpp", "frontend/cpp/value_methods.cpp", "frontend/cpp/function_types.cpp"}
		rows[i].Evidence = cppInterfaceSourceEvidence()
	}
}
