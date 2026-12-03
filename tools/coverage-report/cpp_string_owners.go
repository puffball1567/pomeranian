package main

func connectCPPSourceStringOwners(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "pointers-nullability", "slices", "aggregates", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " Hosted Box<string> and Array<Box<string>> support owned byte-string payloads, independent reads/writes, inferred transfers/borrows, record fields, source type exports and all existing owner-array operations. Standalone source Ref aliases are publishable without creating or extending a reference lifetime; nested reference publication stays rejected. Lexical Ref<string> observations return independent checked string values; live observers still block mutation/movement and cannot escape. String headers and hosted dependencies are discovered even through otherwise-unused owner/reference signatures. Payload construction/write and staged callback arguments move their private value temporaries instead of making redundant character-buffer copies. Array transfers preserve the Box and its character buffer; string value observations/callbacks keep their ordinary copy-allocation cost. BoundedBox and shared/weak payload profiles remain numeric/boolean."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_values.cpp", "frontend/cpp/owned_values.hpp", "frontend/cpp/safe_references.cpp", "frontend/cpp/bounded_boxes.cpp", "frontend/cpp/shared_boxes.cpp", "frontend/cpp/owned_arrays.cpp", "frontend/cpp/source_type_exports.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/string_owners_test.go", "TestCPPFrontendStringOwners"},
			backendEvidence{"internal/cppfrontendtest/string_owners_validation_test.go", "TestCPPFrontendStringOwnerShapes"},
			backendEvidence{"internal/cppfrontendtest/string_owners_validation_test.go", "TestCPPFrontendStringOwnerRejections"},
			backendEvidence{"internal/cppfrontendtest/string_owners_validation_test.go", "TestCPPFrontendStringOwnerCompilerMemory"},
			backendEvidence{"internal/cppfrontendtest/string_owners_allocations_test.go", "TestCPPFrontendStringOwnerAllocations"})
	}
}
