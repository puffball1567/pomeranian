package main

const cppDynamicCollectionScope = " Array<T>.length and non-mutating toReversed/slice/indexOf/lastIndexOf/includes support scalar/string values, generic scalar-array wrappers, contextual dynamic literals and independent copied results. Dynamic slice clips optional int64 relative endpoints; search supports an optional int64 relative start, ordinary equality and normal missing results. Empty inputs and INT64_MIN/MAX positions do not trap. Operands are staged once in source order, with independent snapshots when later effects require them and borrow/consume checks retained across stages."

func cppDynamicCollectionEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/dynamic_collections_test.go", "TestCPPFrontendDynamicCollectionsDifferential"},
		{"internal/cppfrontendtest/dynamic_collections_integration_test.go", "TestCPPFrontendDynamicCollectionsModules"},
		{"internal/cppfrontendtest/dynamic_collections_integration_test.go", "TestCPPFrontendDynamicCollectionsLibrary"},
		{"internal/cppfrontendtest/dynamic_collections_validation_test.go", "TestCPPFrontendDynamicCollectionsCompilerMemory"},
		{"internal/cppfrontendtest/dynamic_collections_validation_test.go", "TestCPPFrontendDynamicCollectionsOwnership"},
	}
}
func connectCPPSourceDynamicCollections(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppDynamicCollectionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_collections.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicCollectionEvidence()...)
	}
}
