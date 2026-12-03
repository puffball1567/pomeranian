package main

const cppDynamicFlatScope = " flat removes one declared array layer at a time from owning or mixed fixed/owning shapes. A stage involving a dynamic row dimension returns an independently owned Array; wholly fixed stages preserve their checked static extent. Constant depths 1..7 compose, including named/pure bounds and zero extents. Constrained generic leaves, records with owning/function fields, flattened nullable function values, source re-exports, conditionals, loop-carried values and fixed-input flatMap with dynamic chunks compose. KIR reuses typed array-flat and independently proves result shape, copy bounds, fixed caps and metadata. Inputs evaluate once per source expression, including empty/discarded results; capacity grows only from actual row contents. Runtime/permissive depth coercion, opaque-parameter shape guessing, capability leaves, public container ABI and freestanding owning allocation remain excluded."

func connectCPPDynamicFlat(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppDynamicFlatScope
		if source {
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares sixteen full scalar/string arrays, two complete record arrays with all projected values/presence flags and a flattened nullable-callback fallback. Exact floating bits and all string bytes are retained across ragged, mixed, depth-seven, empty and independently changed copies. Sixteen effect rows require trace 12345789/eight calls when reached and zero otherwise. Twenty-four compiler sources cover six accepted and eighteen normally rejected cases."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_flat.cpp", "frontend/cpp/constant_bounds.cpp", "frontend/cpp/check.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_dynamic_flat_test.go", "TestCPPFrontendDynamicFlat"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/array_flat.go", "kir/dynamic_array_flat.go", "kir/validate_expression.go", "kir/emit_cpp_expression.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_array_flat_test.go", "TestDynamicArrayFlatContractAndTransport"}, backendEvidence{"kir/dynamic_array_flat_test.go", "TestDynamicArrayFlatGenericProof"})
		}
	}
}
