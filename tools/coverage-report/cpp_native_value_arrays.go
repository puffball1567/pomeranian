package main

const cppNativeValueArraysScope = " Native constructor/member/free/static bindings exchange independent std::array values with scalar or nominal enum leaves, including empty/nested arrays. The inline snapshot profile caps rank at eight and total leaf slots at 4096; owning string leaves are also admitted by the separate string-array extension, while resource owners and dynamic containers remain excluded. Four explicit reference-result modes copy arrays before receiver/argument release, and array value/const-reference/rvalue-reference arguments borrow only wrapper-local snapshots. Clang discovery resolves array aliases with their declaration scope and exact extents, distinguishes volatile qualifiers from identifiers and rejects unsupported shapes. Go/native C++ comparisons include all eleven scalar types, enum arrays, five result forms, constructor inputs, post-copy mutation, nested/empty shapes and heap cleanup. Real std::optional fixed-array dereference, public CLI and separate C++/C ABI scalar exports exercise the boundary. General array template discovery, raw C arrays, spans, arbitrary class arrays and escaping references remain separate work."

func connectCPPSourceNativeValueArrays(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "cpp-foreign-functions", "cpp-foreign-objects", "returns", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeValueArraysScope
		if rows[i].ID == "arrays" || rows[i].ID == "cpp-foreign-functions" || rows[i].ID == "cpp-foreign-objects" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_value_arrays.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, []backendEvidence{
			{"internal/cppfrontendtest/native_value_arrays_test.go", "TestCPPFrontendNativeValueArrays"},
			{"internal/cppfrontendtest/native_value_arrays_stdlib_test.go", "TestCPPFrontendNativeValueArrayStandardLibrary"},
			{"internal/cppfrontendtest/native_value_arrays_integration_test.go", "TestCPPFrontendNativeValueArrayCLI"},
			{"internal/cppfrontendtest/native_value_arrays_library_test.go", "TestCPPFrontendNativeValueArrayLibrary"},
			{"internal/cppfrontendtest/native_value_arrays_validation_test.go", "TestCPPFrontendNativeValueArrayRejections"},
			{"internal/cppfrontendtest/native_value_arrays_validation_test.go", "TestCPPFrontendNativeValueArrayDiscoveryGuards"},
		}...)
	}
}
