package main

const cppAutomaticValueFlowScope = " Conditional Maps retain lazy, independently owned branch results, including generic nested Maps. Lexical defer snapshots recursively retain Maps, arrays/records owning Maps and nullable capture-free function values, including Map-returning functions. Complex values, their fixed arrays, callable signatures and nominal value-class snapshots retain component representations under the existing floating policy. Generic registration inside a generic caller requires a universal copy bound for every symbolic leaf; unbounded parameters, resource/reference/capability leaves and escaping bound closures remain rejected. Branches do not become comparable and no reference into a Map is exposed. Discarded generic call results also require a universal copy proof. No new runtime, trusted operation, manual lifetime or separate heap-allocated defer guard is introduced."

func connectCPPAutomaticValueFlow(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "maps", "arrays", "slices", "aggregates", "portable-generics", "closures-function-values", "deferred-cleanup":
		default:
			continue
		}
		rows[i].Scope += cppAutomaticValueFlowScope
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/deferred_snapshots.cpp", "frontend/cpp/dynamic_array_elements.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/value_flow_test.go", "TestCPPFrontendAutomaticValueFlow"})
			rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix checks complete retained Map/array/record payloads and callable results through module re-exports. A separate 512-pair complex snapshot matrix checks both widths and generic/class/callable storage. Another 128 effect rows check reached branches, registration order, snapshots, loop exits, source-error unwinding and cleanup; compiler-memory inputs cover acceptance and normal rejection."
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/conditional_expression.go", "kir/deferred_calls.go", "kir/deferred_snapshots.go", "kir/validate_statements.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/value_flow_test.go", "TestMapConditionalTransport"}, backendEvidence{"kir/value_flow_test.go", "TestDeferredRecursiveCopyProof"})
		}
	}
}
