package main

const cppNativeFreeValuesScope = " Ordinary ownerless C++ free/static functions accept bounded scalar/enum/fixed-array T&&/const T&& snapshots and owning-string mutable/const rvalues or const string-view references. Four explicit lvalue/rvalue reference-result modes copy supported snapshots/strings, including static/global results with no parameters. Exact pointers and Clang declarations preserve categories; nonescape is required for borrowed inputs, while result validity uses an independent until-copy promise. Mutable/rvalue string results copy through a const reference so native global storage is not silently moved out. Go/native C++ matrices compare complete floating words, array contents, binary strings, post-mutation source inputs, category counters and global storage before clear. Actual std::move/std::forward scalar/array/string specializations, CLI and separate C++/C ABI scalar clients exercise the boundary. Receiver discards remain instance-only; C linkage, mutable lvalue inputs, resource copies, dangling native results and arbitrary external preconditions do not gain support."

func connectCPPSourceNativeFreeValues(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "strings", "floating-point", "cpp-foreign-functions", "returns", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeFreeValuesScope
		if rows[i].ID == "cpp-foreign-functions" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_generate.go", "internal/cppbindings/discovery_reference_results.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, []backendEvidence{
			{"internal/cppfrontendtest/native_free_value_calls_test.go", "TestCPPFrontendNativeFreeValueCalls"},
			{"internal/cppfrontendtest/native_free_value_calls_stdlib_test.go", "TestCPPFrontendNativeFreeValueCallsStandardLibrary"},
			{"internal/cppfrontendtest/native_free_value_calls_integration_test.go", "TestCPPFrontendNativeFreeValueCallsCLI"},
			{"internal/cppfrontendtest/native_free_value_calls_library_test.go", "TestCPPFrontendNativeFreeValueCallsLibrary"},
			{"internal/cppfrontendtest/native_free_value_calls_validation_test.go", "TestCPPFrontendNativeFreeValueCallsRejections"},
			{"internal/cppfrontendtest/native_free_value_calls_validation_test.go", "TestCPPFrontendNativeFreeValueCallsDiscoveryGuards"},
		}...)
	}
}
