package main

const cppOwnerSelectionScope = " Conditional results may transfer a whole Box, BoundedBox, native C++ object or supported owning record, including same-source/nested alternatives, selected constructors, record literals and owner-returning direct calls. Only the reached branch runs; whole-variable branches move once and branch-aware joins make every possibly transferred input unavailable until reinitialization. Consumption inference reaches selecting function parameters and callers. Nine Box payload families, const transfers, callback-local selection, independent string snapshots, separate public C++/scalar C ABI wrappers and zero/one/two-slot pools compose without user moves or release calls. Partial field extraction, unproved conditional reference results, owner-bearing containers/callables, generic owner specialization and self-dependent replacement remain rejected. Typed structured C++ returns expose exclusive moves to Koichiro and add no runtime join bookkeeping."

func connectCPPSourceOwnerSelection(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "closures-function-values", "cpp-bounded-memory", "c-abi-exports", "local-bindings":
		default:
			continue
		}
		rows[i].Scope += cppOwnerSelectionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owner_selection_test.go", "TestCPPFrontendOwnerSelection"})
	}
}
