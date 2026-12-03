package main

const cppFieldReplacementScope = " Direct scalar Box fields of existing mutable owning records may be replaced with matching fresh, transferred, factory-returned or selected whole Boxes. The RHS completes before C++ move assignment installs the incoming owner and releases the old allocation; the containing record remains initialized and mutably borrowed. Incoming variables/parameters are consumed, conditional alternatives retain moved-state joins, and forwarded/recursive calls infer these effects. Factories may read-borrow the old field while constructing an independent replacement. Nine payload families, callback-local records, metadata snapshots/updates, later whole-record transfers, public value-only C++/C ABI wrappers and zero/one/two-slot checked RHS values compose. Const/borrowed/moved roots, partial field extraction/self-move, mismatched payloads, compound owner updates and same-root called mutation/consumption in the RHS remain rejected. General resource payloads, nested owning storage, owner loops and escaping field references remain outside this scope."

func connectCPPSourceFieldReplacement(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFieldReplacementScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/value_writes.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/field_replacement_test.go", "TestCPPFrontendFieldReplacement"})
	}
}
