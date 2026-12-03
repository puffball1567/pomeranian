package main

const cppEnumOrderingScope = " Scoped native enum values support default fixed/dynamic array sorting, stable cached-key sorting and ordered generic comparisons without acquiring integer/number operators. Ordered defaults, forwarding, rest minima, contextual callbacks and standard clamp/inRange preserve exact enum identity and underlying signedness. A three-module 64×464 handwritten-Go matrix covers eight widths, stable duplicate keys, independent nested value copies, empty/singleton arrays and 12 ordered native effect calls per input. Native C++ concepts admit only enum identities present in the checked module and retain scoped/representation/ADL guards. Floating default/key ordering, source enum declarations and public native-enum ABI remain excluded."

func cppEnumOrderingEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_ordering_test.go", "TestCPPFrontendEnumOrdering"},
		{"internal/cppfrontendtest/enum_ordering_validation_test.go", "TestCPPFrontendEnumOrderingRejections"},
		{"internal/cppfrontendtest/enum_ordering_validation_test.go", "TestCPPFrontendEnumOrderingCompilerMemory"},
		{"internal/cppfrontendtest/enum_ordering_integration_test.go", "TestCPPFrontendEnumOrderingCLI"},
		{"internal/cppfrontendtest/enum_ordering_integration_test.go", "TestCPPFrontendEnumOrderingLibrary"},
	}
}

func connectCPPSourceEnumOrdering(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "portable-generics", "standard-library":
		default:
			continue
		}
		rows[i].Scope += cppEnumOrderingScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/value_ordering.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/dynamic_algorithms.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppEnumOrderingEvidence()...)
	}
}
