package main

const cppOwnerArgumentScope = " Direct nongeneric calls stage existing concrete Box, flat owning-record, native-owner and BoundedBox variables by reference alongside ordered stateful value arguments. Readonly/mutable borrows and consuming parameters retain their checked modes; staging adds no owner copy, move or allocation. Independent scalar snapshots, complete call traces, nine Box payload families, zero/one/two bounded slots, callback-local owners and separate C++/scalar C ABI clients have handwritten Go comparisons. Same-owner exclusive aliases, const mutation, live-reference conflicts and caller use after consume remain rejected. Consuming field arguments, symbolic generic or indirect owner calls, task operands and unproved shared-handle temporaries remain outside this sequencing profile. Native binding contracts remain explicitly trusted."

func connectCPPSourceOwnerArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppOwnerArgumentScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/native_objects.cpp", "frontend/cpp/owned_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owner_arguments_test.go", "TestCPPFrontendOwnerArguments"})
	}
}
