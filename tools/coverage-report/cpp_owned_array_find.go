package main

func connectCPPSourceOwnedArrayFind(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " find/findLast/findOr/findLastOr also accept read-only Array<Box<T>> inputs, with explicit arrayBoxFind/arrayBoxFindLast/arrayBoxFindOr/arrayBoxFindLastOr spellings. Predicates receive independent scalar/string payload snapshots and optional original int64 indices; forward/reverse scans short-circuit, retain owners/identity/capacity and return copied values rather than owners or element references. Presence results are {ok:boolean,value:T}, zero initialized on absence; fallback forms return T and evaluate their matching typed fallback once after callback captures, even on hits and empty inputs. Generic/overloaded/method predicates, non-null callback fallbacks, independent const captures, temporary fields and source modules reuse the same checks. Selected payloads are copied once more after a predicate match so unsuccessful string candidates need no retained duplicate. Integer searches add zero algorithm allocations/releases; heap-owning payload/capture copies and callback bodies keep normal costs."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_find.cpp", "frontend/cpp/owned_array_find.hpp", "frontend/cpp/owned_array_algorithms.cpp", "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_find_test.go", "TestCPPFrontendOwnedArrayFind"},
			backendEvidence{"internal/cppfrontendtest/owned_array_find_test.go", "TestCPPFrontendOwnedArrayFindCanonicalIR"},
			backendEvidence{"internal/cppfrontendtest/owned_array_find_validation_test.go", "TestCPPFrontendOwnedArrayFindShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_find_validation_test.go", "TestCPPFrontendOwnedArrayFindRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_find_validation_test.go", "TestCPPFrontendOwnedArrayFindCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_find_allocations_test.go", "TestCPPFrontendOwnedArrayFindAllocations"})
	}
}
