package main

const cppTemporaryFieldScope = " Checked concrete calls can borrow scalar Box fields of independent temporary or selected flat owning records, including mutable field borrows. Ordered materialization retains the whole record and its other owners through later operands and invocation; named-record field consumption remains forbidden. Nested/merged records, multiple independent field arguments, closed generic copy values, callbacks, loops and Box/bounded/native factories compose. Go models compare nine scalar payload families, complete NUL/value/event strings, zero/one/two-slot behavior and exact native cleanup; separate C++/scalar C ABI clients and ordered-local allocation probes supply additional evidence. Original-source aliases, const mutation, live references, moved-state joins, escaping references, symbolic/resource signatures and named-record partial transfers keep their ordinary restrictions. No new allocator, refcount or runtime lifetime wrapper is added."

func connectCPPSourceTemporaryFields(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppTemporaryFieldScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/temporary_fields_test.go", "TestCPPFrontendTemporaryFields"})
	}
}
