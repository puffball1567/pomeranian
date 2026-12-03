package main

import "strings"

const cppGenericFunctionValuesScope = " Concrete generic function references accept explicit type arguments or infer every parameter from a complete callback signature, including its result. Named/default/nested namespace imports retain the defining generic. Callback arguments/results, fixed arrays and records of callbacks, optional calls, null coalescing, constrained operations and fixed/dynamic-array factories compose. KIR preserves concrete type arguments on function-ref; C++ emits a capture-free value-ABI thunk whose internal read borrows refer only to owned invocation snapshots. No std::function allocation or runtime type dictionary is introduced. Twelve scalar/string families across 96 inputs compare complete values, floating bits and owning bytes with handwritten Go; separate C++/C clients check aggregate copy isolation and a returned scalar callback. Full pointer arity is required for arbitrary runtime pointers; defaults on proved source aliases are separate frontend metadata. Missing inference evidence without declared type defaults, undeclared or unproved type parameters, owner/reference/capability specializations, mutable-borrow adaptation, generic rest values, generic overload groups and foreign callback ABI contracts remain rejected."

func connectCPPGenericFunctionValues(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "closures-function-values":
		case "source-module-imports":
			if !source {
				continue
			}
		default:
			continue
		}
		rows[i].Scope += cppGenericFunctionValuesScope
		rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "generic function values, ", "")
		if rows[i].ID == "portable-generics" {
			rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "inference from result context", "direct-call result-context inference")
		}
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_types.cpp", "frontend/cpp/generic_function_values.cpp")
		if !source {
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_function_value.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_generic_function_values_test.go", "TestCPPFrontendGenericFunctionValues"})
		if !source {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_function_value_test.go", "TestGenericFunctionValueTransportAndEmission"})
		}
	}
}
