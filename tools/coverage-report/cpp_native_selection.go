package main

const cppNativeSelectionScope = " Conditional native C++ owner results transfer whole variables or invoke only the selected constructor/factory, with same-source and nested selections, inferred consuming function parameters, closed generic returning calls, replacement and callback-local owners. Branch joins reject every possibly transferred source until reinitialization; unselected caller bindings keep their runtime lifetime while unreturned consuming parameters release on function exit. Handwritten Go comparisons cover values, complete NUL/event strings, exact native creation/release/live counters and bounded observations at capacities zero/one/two. Separate C++/scalar C ABI clients and a handwritten native C++ move/allocation baseline compose. Unproved temporary input lifetimes and partial native fields, borrowed transfers, self-dependent replacement, resource type arguments, captures/containers and public owner ABI retain their restrictions. Existing typed branches and checked moves add no allocator, refcount or runtime join flag."

func connectCPPSourceNativeSelection(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppNativeSelectionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/native_selection_test.go", "TestCPPFrontendNativeSelection"})
	}
}
