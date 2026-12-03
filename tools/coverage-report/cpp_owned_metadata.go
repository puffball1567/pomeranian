package main

const cppOwnedMetadataScope = " Supported owning records permit copyable metadata field/path assignments and compound updates without transferring their Box owners. Scalars, strings, nested copyable records, fixed-array elements and dynamic-array/Map field replacement retain value semantics and inferred whole-record mutable borrowing through direct/forwarded/recursive calls. Selectors precede RHS evaluation once; read-only root observations are allowed, while called mutation/consumption of that root in selectors or RHS, const/borrowed/moved roots and partial owner-field moves remain rejected. Lazy calls, prior independent snapshots, Box payload writes, callback-local records, subsequent whole spread/transfer, nine Box payload families, public value-only C++/C ABI wrappers and zero/one/two-slot checked observations compose. Owner loops, nested owning storage, partial field transfers and escaping mutable references remain outside this scope."

func connectCPPSourceOwnedMetadata(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppOwnedMetadataScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/value_writes.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_metadata_test.go", "TestCPPFrontendOwnedMetadata"})
	}
}
