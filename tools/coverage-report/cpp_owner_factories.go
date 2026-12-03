package main

const cppOwnerFactoryScope = " Checked bounded snapshots in ordered mixed calls accept direct factories with stable Box, flat owning-record or bounded-owner arguments and stable borrowed Box fields. Closed recursively copyable generic arguments compose; inferred read/mutate/consume modes and whole-expression alias checks remain enforced. Capacity-zero/one/two Go models cover scalar payload families, selected transfers, retained-token exhaustion, pre-callee slot release, complete event strings and separate C++/scalar C ABI clients. Partial field moves, reference/shared/task/channel factory arguments and symbolic/resource type arguments remain excluded. Existing staging and ownership flow add no allocator, refcount or lifetime wrapper."

func connectCPPSourceOwnerFactories(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppOwnerFactoryScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owner_factories_test.go", "TestCPPFrontendOwnerFactories"})
	}
}
