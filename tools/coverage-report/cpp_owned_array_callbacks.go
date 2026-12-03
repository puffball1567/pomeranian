package main

func connectCPPSourceOwnedArrayCallbacks(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += " arrayBoxTransform updates scalar payloads in existing Boxes, arrayBoxRetain stably compacts owners in the existing vector and frees removed Boxes, and read-only arrayBoxCountIf counts matching payloads without consuming the array. Callbacks receive copied payloads and an optional original int64 index; each is called once per original element in order. Named/generic/overloaded callbacks, captured const arrows, copyable method receivers and proven non-null fallbacks reuse the synchronous callback pipeline. Independent copyable captures are staged once; owner/reference captures, null callbacks and reentrant access to the receiver are rejected. No Box clone, reference escape or survivor-vector allocation is introduced."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_callbacks.cpp", "frontend/cpp/owned_array_callbacks.hpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/check.cpp", "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/array_callback_overloads.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/owned_array_callbacks_test.go", "TestCPPFrontendOwnedArrayCallbacks"},
			backendEvidence{"internal/cppfrontendtest/owned_array_callbacks_validation_test.go", "TestCPPFrontendOwnedArrayCallbackShapes"},
			backendEvidence{"internal/cppfrontendtest/owned_array_callbacks_validation_test.go", "TestCPPFrontendOwnedArrayCallbackRejections"},
			backendEvidence{"internal/cppfrontendtest/owned_array_callbacks_validation_test.go", "TestCPPFrontendOwnedArrayCallbackCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/owned_array_callbacks_allocations_test.go", "TestCPPFrontendOwnedArrayCallbackAllocations"})
	}
}
