package main

const cppFloatingOwnersScope = " Box, BoundedBox, Ref, SharedBox and WeakBox accept concrete float32/float64 payloads with matching-width construction, observations and updates. Existing automatic lifetime, field transfer and borrow/consume rules apply. Signature-only or null floating handles retain IEEE and fast/finite-math guards. Raw IEEE bit patterns, signed zero and NaN payloads are compared with handwritten Go across capacities zero/one/two, including mixed-width slot reuse, separate clients and private owners behind scalar C ABI exports. A finite allocation probe measures existing-owner reads/writes, Ref/shared/weak copies and bounded reuse without additional heap work. Complex, generic and aggregate owner payloads remain outside this addition."

func connectCPPSourceFloatingOwners(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "floating-point", "automatic-ownership", "borrowing-aliases", "shared-weak-references", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFloatingOwnersScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp", "frontend/cpp/shared_boxes.cpp", "frontend/cpp/safe_references.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/floating_owners_test.go", "TestCPPFrontendFloatingOwners"})
	}
}
