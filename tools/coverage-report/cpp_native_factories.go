package main

const cppNativeFactoryScope = " Stable native C++ object variables can feed direct Box, flat owning-record and bounded-owner factories in lazy selections and checked bounded observations. Native scalar calls also compose with ternary conditions/branches and short-circuit booleans. Inferred readonly/mutable/consume modes remain enforced; closed copy-value generic arguments compose. Handwritten Go models compare full values/event strings, native mutation and exact resource cleanup at capacities zero/one/two; native move/allocation probes and separate C++/scalar C ABI clients supply additional evidence. Same-root exclusive siblings, const mutation, use after possible consumption, unproved temporary input lifetimes, resource/symbolic type arguments and indirect owner signatures remain rejected. Independent native results also use the native owner-selection proof; no new allocator or runtime ownership representation is introduced."

func connectCPPSourceNativeFactories(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppNativeFactoryScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/native_factories_test.go", "TestCPPFrontendNativeFactories"})
	}
}
