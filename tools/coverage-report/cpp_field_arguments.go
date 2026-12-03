package main

const cppFieldArgumentScope = " Direct nongeneric mixed calls borrow direct scalar Box fields of existing flat owning-record variables alongside ordered stateful value operands. Field reads/updates retain native references, whole-record exclusivity, constness and live-reference checks; named-record partial field consumption stays rejected. Stable field observations also compose inside copyable sibling trees, whole-record consuming calls, forwarded/recursive helpers, lazy controls and callback-local records. Nine payload families, complete Go event/value comparisons, zero/one/two-slot bounded observations, allocation counters and separate C++/scalar C ABI clients supply evidence. Borrow staging adds no owner allocation, release, copy or move. Unproved field-base lifetimes, partial extraction, symbolic generic/indirect owner signatures, unproved lifetime-bearing inputs and public owner ABI remain unsupported."

func connectCPPSourceFieldArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFieldArgumentScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/records.cpp", "frontend/cpp/owned_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/field_arguments_test.go", "TestCPPFrontendFieldArguments"})
	}
}
