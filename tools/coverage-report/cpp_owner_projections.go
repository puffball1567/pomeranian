package main

const cppOwnerProjectionScope = " Lazy copy-value expressions read metadata and Box payload fields from supported owning records without copying or consuming an existing whole record. Read-only direct calls may borrow field owners, including from temporary factories and whole-record selections; factories may borrow such a field while creating a fresh independent owner. Whole-record selection/consumption retains moved-state joins, and consuming field calls, mutable calls on const/temporary bases and partial extraction remain rejected. Nine Box payload families, complete NUL/long strings, fixed/dynamic-array and Map snapshots, nested copyable metadata, callback-local factories and separate C++/scalar C ABI wrappers compose. Copyable projection results participate in ordered arithmetic with bounded observations at zero/one/two slots. Capturing outer owners, partial owner moves, owner containers, generic owner specialization and public owner ABI remain outside the supported scope."

func connectCPPSourceOwnerProjections(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "closures-function-values", "cpp-bounded-memory", "c-abi-exports", "local-bindings":
		default:
			continue
		}
		rows[i].Scope += cppOwnerProjectionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/records.cpp", "frontend/cpp/owned_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owner_projections_test.go", "TestCPPFrontendOwnerProjections"})
	}
}
