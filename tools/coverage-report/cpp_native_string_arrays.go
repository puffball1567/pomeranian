package main

const cppNativeStringArraysScope = " Native std::array values with owning std::string leaves map to fixed source string arrays, retaining the existing rank-eight/4096-slot shape budget. Constructors, instance methods, owner-argument and ownerless free/static functions accept value/const-reference/mutable-rvalue/const-rvalue snapshots and value or four until-copy reference result categories. Reference results bind through const storage before copying, including T&&, so live native strings are not silently moved. Nested/empty arrays, exact constructor categories, native mutation/consumption, actual std::move/std::forward, binary/heap-sized byte strings and separate public C++/C ABI scalar clients have differential tests. Source memory management is automatic; pointer/span/inout profiles and general native record/resource arrays are not broadened, and shape slots do not bound string-byte allocation."

func connectCPPSourceNativeStringArrays(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "strings", "cpp-foreign-functions", "cpp-foreign-objects", "returns", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeStringArraysScope
		if rows[i].ID == "arrays" || rows[i].ID == "cpp-foreign-functions" || rows[i].ID == "cpp-foreign-objects" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_value_arrays.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, []backendEvidence{
			{"internal/cppfrontendtest/native_string_arrays_test.go", "TestCPPFrontendNativeStringArrays"},
			{"internal/cppfrontendtest/native_string_arrays_stdlib_test.go", "TestCPPFrontendNativeStringArraysStandardLibrary"},
			{"internal/cppfrontendtest/native_string_arrays_library_test.go", "TestCPPFrontendNativeStringArraysLibrary"},
			{"internal/cppfrontendtest/native_string_arrays_integration_test.go", "TestCPPFrontendNativeStringArraysCLI"},
			{"internal/cppfrontendtest/native_string_arrays_validation_test.go", "TestCPPFrontendNativeStringArraysRejections"},
			{"internal/cppfrontendtest/native_string_arrays_validation_test.go", "TestCPPFrontendNativeStringArraysDiscoveryGuards"},
		}...)
	}
}
