package main

const cppNativeViewReferencesScope = " Four explicit std::string_view reference-result modes copy mutable/const lvalue or rvalue descriptors before full-expression temporaries expire, then copy bytes while backing storage remains live; empty/null views are guarded. Methods, consuming receivers, owner-argument calls and ordinary free/static/global results preserve exact pointer signatures, aliases, constness and until-copy contracts. New mutable/const string-view rvalue inputs borrow only owning wrapper snapshots. Const-view-reference arguments use an explicit const-reference cast and matching constructor trait, so an available rvalue constructor cannot silently win. Go/native C++ comparisons include binary/UTF-8 strings, descriptor mutation, post-owner-release copies, exact constructor counters and null views. Actual std::string_view assignment uses reviewed globally backed descriptors whose owners die before backing storage is cleared. CLI and separate public C++/C ABI scalar clients exercise the boundary. No persistent source view/reference, mutable lvalue input, allocator, refcount or manual release API is added."

func connectCPPSourceNativeViewReferences(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "cpp-foreign-functions", "cpp-foreign-objects", "returns", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeViewReferencesScope
		switch rows[i].ID {
		case "strings", "cpp-foreign-functions", "cpp-foreign-objects":
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_string_view_references.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, []backendEvidence{
			{"internal/cppfrontendtest/native_view_references_test.go", "TestCPPFrontendNativeViewReferences"},
			{"internal/cppfrontendtest/native_view_references_stdlib_test.go", "TestCPPFrontendNativeViewReferencesStandardLibrary"},
			{"internal/cppfrontendtest/native_view_references_integration_test.go", "TestCPPFrontendNativeViewReferencesCLI"},
			{"internal/cppfrontendtest/native_view_references_library_test.go", "TestCPPFrontendNativeViewReferencesLibrary"},
			{"internal/cppfrontendtest/native_view_references_validation_test.go", "TestCPPFrontendNativeViewReferencesRejections"},
			{"internal/cppfrontendtest/native_view_references_validation_test.go", "TestCPPFrontendNativeViewReferencesDiscoveryGuards"},
		}...)
	}
}
