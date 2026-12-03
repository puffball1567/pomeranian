package main

const cppNativeArgumentScope = " Native constructors, direct owned factories, nested calls and selected whole native owners can be passed directly into checked concrete calls. Materialized owner locals retain native resources through later operand evaluation and the callee; readonly/mutable borrows use references and consuming parameters move only at the final call. Native scalar lazy calls, generic copy-value recipients, local callbacks, fixed-trip loop calls, Box/bounded factories and pre-callee bounded snapshot release compose. Go models compare full values, complete NUL/event strings, live phases and exact resource cleanup at capacities zero/one/two; a handwritten C++ ordered-local baseline compares moves and allocation. Aliases, const mutation, use after transfer, unclosed/resource generic calls and reference/shared/task/channel input lifetimes remain rejected. No allocator, refcount or new runtime owner representation is added."

func connectCPPSourceNativeArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppNativeArgumentScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/native_arguments_test.go", "TestCPPFrontendNativeArguments"})
	}
}
