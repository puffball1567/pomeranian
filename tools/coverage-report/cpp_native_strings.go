package main

const cppNativeStringsScope = " Native constructors/methods/free/static calls exchange owning source strings through explicit std::string value/const-reference/rvalue-reference and std::string_view value/const-reference argument modes. String values return by value; four reference categories copy through a const string reference, including T&&, so borrowing does not silently move native contents. Explicit until-copy views materialize length-delimited owning bytes, guarding default empty views. Clang target probes preserve standard-library ABI identity, result aliases and exact signatures; mutable string/view-reference inputs and wide/custom strings and unselected views remain outside this profile. Go/native C++ comparisons preserve NUL, arbitrary bytes, UTF-8, empty/SSO/heap strings, unchanged rvalue-copy owners and cleanup. Real optional<string> references, public CLI, separate public C++ string calls and scalar C ABI calls exercise the boundary. New string rvalue arguments move or const-bind only independent owning snapshots; caller strings survive reuse. Three-way constructor/member/free/static overloads, const aliases, source reuse and native category/resource counters have Go/C++ differential evidence. View reference-result categories and mutable/const view rvalue arguments have an explicit separate copy profile. Strings remain excluded from trivial native fixed-array snapshots; no new allocator, source alias or manual memory API is introduced."

func connectCPPSourceNativeStrings(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "cpp-foreign-functions", "cpp-foreign-objects", "returns", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeStringsScope
		if rows[i].ID == "strings" || rows[i].ID == "cpp-foreign-functions" || rows[i].ID == "cpp-foreign-objects" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_strings.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, []backendEvidence{
			{"internal/cppfrontendtest/native_string_arguments_test.go", "TestCPPFrontendNativeStringArguments"},
			{"internal/cppfrontendtest/native_string_arguments_stdlib_test.go", "TestCPPFrontendNativeStringArgumentsStandardLibrary"},
			{"internal/cppfrontendtest/native_string_arguments_integration_test.go", "TestCPPFrontendNativeStringArgumentsCLI"},
			{"internal/cppfrontendtest/native_string_arguments_library_test.go", "TestCPPFrontendNativeStringArgumentsLibrary"},
			{"internal/cppfrontendtest/native_string_arguments_validation_test.go", "TestCPPFrontendNativeStringArgumentsRejections"},
			{"internal/cppfrontendtest/native_string_arguments_validation_test.go", "TestCPPFrontendNativeStringArgumentsDiscoveryGuards"},
			{"internal/cppfrontendtest/native_string_values_test.go", "TestCPPFrontendNativeStringValues"},
			{"internal/cppfrontendtest/native_string_values_stdlib_test.go", "TestCPPFrontendNativeStringValueStandardLibrary"},
			{"internal/cppfrontendtest/native_string_values_integration_test.go", "TestCPPFrontendNativeStringValueCLI"},
			{"internal/cppfrontendtest/native_string_values_library_test.go", "TestCPPFrontendNativeStringValueLibrary"},
			{"internal/cppfrontendtest/native_string_values_validation_test.go", "TestCPPFrontendNativeStringValueRejections"},
			{"internal/cppfrontendtest/native_string_values_validation_test.go", "TestCPPFrontendNativeStringValueDiscoveryGuards"},
		}...)
	}
}
