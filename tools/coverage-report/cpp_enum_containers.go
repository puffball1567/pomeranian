package main

const cppEnumContainerScope = " Scoped native enum leaves now compose with independently owned Array<T> elements and Map<K,V> values, recursively copyable records/fixed arrays, value-only callbacks and nested dynamic containers. Exact native identity and representation survive generic copy wrappers and source type imports. An eight-width, three-module corpus compares 64×520 observations with handwritten Go, including checked failures, snapshot isolation, nested value updates and ordered native effects. Resource-bearing elements and public container/native-enum ABI remain excluded; storage stays hosted automatic RAII."

func cppEnumContainerEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_containers_test.go", "TestCPPFrontendEnumContainers"},
		{"internal/cppfrontendtest/enum_containers_validation_test.go", "TestCPPFrontendEnumContainersRejections"},
		{"internal/cppfrontendtest/enum_containers_validation_test.go", "TestCPPFrontendEnumContainersCompilerMemory"},
		{"internal/cppfrontendtest/enum_containers_integration_test.go", "TestCPPFrontendEnumContainersLibrary"},
		{"internal/cppfrontendtest/enum_containers_integration_test.go", "TestCPPFrontendEnumContainersCLI"},
		{"internal/cppfrontendtest/enum_containers_integration_test.go", "TestCPPFrontendEnumContainersTypeOnly"},
		{"internal/cppfrontendtest/enum_containers_integration_test.go", "TestCPPFrontendEnumContainersABIBoundaries"},
		{"internal/cppfrontendtest/enum_containers_example_test.go", "TestCPPFrontendEnumContainersExample"},
	}
}

func connectCPPSourceEnumContainers(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" && rows[i].ID != "maps" {
			continue
		}
		rows[i].Scope += cppEnumContainerScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_array_elements.cpp", "frontend/cpp/native_enums.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppEnumContainerEvidence()...)
	}
}
