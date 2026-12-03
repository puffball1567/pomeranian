package main

const cppOwnerTemporaryScope = " Direct checked concrete calls accept independent Box, bounded-owner and flat owning-record constructors, factories, selections and nested calls alongside native owners. Owned locals retain each resource through later operands and borrow/mutable/consume invocation; scalar Box observations and checked bounded snapshots end temporary lifetimes before later operands. Closed copied generic values, callback-local evaluation, loops, mixed native/resource factories and separate C++/scalar C ABI clients compose. Handwritten Go models compare complete values/NUL/event strings and zero/one/two-slot exhaustion/reuse; ordered-local C++ probes compare observed allocation/release deltas. Named-record partial field transfers, unproved record-base lifetimes, resource/symbolic generic signatures, lifetime-bearing factory inputs and unsafe aliases remain excluded. No allocator, refcount, owner representation or manual release API is added."

func connectCPPSourceOwnerTemporaries(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppOwnerTemporaryScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owner_temporaries_test.go", "TestCPPFrontendOwnerTemporaries"})
	}
}
