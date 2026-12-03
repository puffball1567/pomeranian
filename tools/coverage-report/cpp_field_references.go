package main

const cppFieldReferenceScope = " boxRef observes direct scalar Box fields of stable whole-record variables, including const/read-borrowed roots. Stored Ref descriptors and aliases freeze the whole containing record until their lexical scope ends; payload/metadata mutation, field replacement, whole transfers and reinitialization remain forbidden during observation. Null/presence/checked reads and pointer identity retain existing Ref semantics without allocation, reference counts or lifetime annotations. Transient observations end with their expression, compose with lazy/copy-value staging, and permit later replacement/move. Nine payload families, independent mutable records, callback-local views, value-only public C++/C ABI wrappers and zero/one/two-slot checked observations compose. Temporary/selected bases, escaped/container/captured references, mutable references, outer-owner transfer backedges and public Ref ABI remain rejected."

func connectCPPSourceFieldReferences(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFieldReferenceScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/safe_references.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/field_refs_test.go", "TestCPPFrontendFieldReferences"})
	}
}
