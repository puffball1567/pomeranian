package main

const cppGenericOwnerScope = " Closed generic instantiations combine concrete resource parameters with copied generic values and ordered stateful siblings. Type arguments have the recursive closed copy-value proof; stable Box/record/native/bounded owner parameters retain their concrete declared identity and borrow/mutable/consume modes. Field borrows, concrete owner returns, inferred/default type arguments, pure symbolic forwarding, value/callback/float/complex/collection specializations, copy isolation and bounded snapshots compose. Go comparisons, native move/resource counters, allocator probes and separate C++/scalar C ABI clients supply evidence. Symbolic stateful owner calls, resource/lifetime-bearing type arguments, partial field moves and indirect owner signatures remain excluded. No generic ownership representation, refcount or new allocator is added."

func connectCPPSourceGenericOwners(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppGenericOwnerScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/owned_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_owners_test.go", "TestCPPFrontendGenericOwners"})
	}
}
