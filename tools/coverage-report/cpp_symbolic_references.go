package main

const cppSymbolicReferenceScope = " Scoped generic function references use declared enclosing type parameters in explicit arguments, complete callback contexts and trailing type defaults. Caller-scope validation separately proves recursive copyable value arguments and forwards the referenced function's constraints, including phantom arguments absent from the value signature. Fixed/owning arrays, copyable record slots and nested callback types compose; missing inference evidence, undeclared or unproved leaves, capabilities and mutable-borrow adapters reject. KIR retains function-ref and canonical scoped type arguments; an existing capture-free value-ABI thunk inside the enclosing C++ template becomes a concrete pointer on instantiation, without a runtime dictionary or closure allocator. Fixed-array callback staging preserves null guards while avoiding GCC dependent-lambda address warnings. Generic rest values, capturing generic closures, foreign callback ABI and public native template export remain separate work."

func connectCPPSymbolicReferences(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "arrays", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppSymbolicReferenceScope
		if source {
			rows[i].Scope += " A 1,280-pair twelve-type matrix checks twenty-four complete values per type plus four wrapping-arithmetic values for each of eight integer widths against handwritten Go (409,600 observations per active mode), preserving exact floating bits and full string bytes across explicit/contextual references, higher-order/returned factories, arrays, records, defaults, conditional/coalesced flows, copies and re-exports. Sixteen effect rows check trace 12435163/eight calls when reached and zero calls otherwise. Twenty-five compiler inputs cover seven accepted and eighteen normally rejected graphs."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_function_values.cpp", "frontend/cpp/generic_callbacks.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/type_parameter_defaults.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_symbolic_references_test.go", "TestCPPFrontendSymbolicReferences"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_reference_context.go", "kir/generic_function_value.go", "kir/function_value.go", "kir/validate_expression.go", "kir/array_algorithms.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_reference_context_test.go", "TestGenericReferenceContextAndTransport"})
		}
	}
}
