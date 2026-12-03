package main

const cppEnumOwnerScope = " Scoped native enums are concrete Box/Ref/Array<Box> payloads across all eight fixed integer widths, preserving header/symbol/representation identity through inferred borrowing, mutation, moves, lexical read-only observations, record fields and source exports. Existing owner-array operations compose with typed enum flags, independent snapshots/clones, callbacks, sorting and extraction. Distinct enums/integers do not mix; live views block mutation/transfer and references cannot escape. Aggregate Box payloads remain outside this slice."

func cppEnumOwnerEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_owners_test.go", "TestCPPFrontendEnumOwners"},
		{"internal/cppfrontendtest/enum_owners_test.go", "TestCPPFrontendEnumOwnersTransport"},
		{"internal/cppfrontendtest/enum_owners_validation_test.go", "TestCPPFrontendEnumOwnersShapes"},
		{"internal/cppfrontendtest/enum_owners_validation_test.go", "TestCPPFrontendEnumOwnersRejections"},
		{"internal/cppfrontendtest/enum_owners_validation_test.go", "TestCPPFrontendEnumOwnersCompilerMemory"},
		{"internal/cppfrontendtest/enum_owners_allocations_test.go", "TestCPPFrontendEnumOwnersAllocations"},
	}
}
func connectCPPSourceEnumOwners(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "slices", "aggregates", "named-types", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppEnumOwnerScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_values.cpp", "frontend/cpp/safe_references.cpp", "frontend/cpp/owned_arrays.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppEnumOwnerEvidence()...)
	}
}
