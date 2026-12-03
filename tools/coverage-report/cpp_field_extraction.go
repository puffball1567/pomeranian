package main

const cppFieldExtractionScope = " Scalar Box fields of independent temporary/selected owning records can transfer into local bindings, returns, consuming arguments, owner selections, record construction and field replacement. Consuming calls retain the whole temporary through later operands and move only the selected field at invocation; other fields release automatically. Existing borrowed-field calls retain their modes. Handwritten Go models cover nine payload families, stored/returned/forwarded/repacked/replaced/selected values, callbacks, loops and bounded/native results at capacities zero/one/two; separate clients and ordered-local C++ allocation comparisons supply evidence. Named-record partial moves, live-reference/source aliases, escaping references, resource/symbolic factory signatures and public owner ABI remain rejected. No manual release, refcount, allocator or runtime ownership wrapper is introduced."

func connectCPPSourceFieldExtraction(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "blocks-conditionals", "portable-generics", "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFieldExtractionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "frontend/cpp/bounded_boxes.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/field_extraction_test.go", "TestCPPFrontendFieldExtraction"})
	}
}
