package main

const cppDynamicExtractScope = " Checked arrayPop, arrayShift and arrayRemoveAt extract the last, first or indexed scalar/string element into {ok,value,rest}. Empty/invalid positions return false, a default value and an unchanged independent remainder; no bounds trap or negative-relative indexing is introduced. All twelve dynamic element families and eight concrete signed/unsigned index widths retain exact types and raw floating payloads. Input and index finish once left-to-right, with staged borrow/consume checks; extracted values and remainders own their storage and clean up automatically. Private generic remainder wrappers, contextual literals under a result-record annotation, destructuring, modules and private use behind scalar C++/C APIs compose. These are copy-producing O(n) value APIs, not JavaScript mutation or constant-time in-place pop; allocator bounds, general resource elements, public vector transport and copy elimination remain pending."

func connectCPPSourceDynamicExtract(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppDynamicExtractScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/dynamic_extract.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/dynamic_extract_test.go", "TestCPPFrontendDynamicExtract"})
	}
}

func connectCPPBackendDynamicExtract(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppDynamicExtractScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_extract.go", "kir/dynamic_collections.go", "kir/dynamic_array_emit.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_extract_test.go", "TestDynamicExtractValidationAndEmission"}, backendEvidence{"kir/dynamic_extract_test.go", "TestDynamicExtractRejections"}, backendEvidence{"kir/dynamic_extract_ownership_test.go", "TestDynamicExtractOwnershipSequencing"}, backendEvidence{"internal/cppfrontendtest/dynamic_extract_test.go", "TestCPPFrontendDynamicExtract"})
	}
}
