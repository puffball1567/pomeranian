package main

const cppSequenceAccessScope = " Read-only .length on fixed/owning arrays and byte strings and .size on Maps reuse existing length operations with one-time receiver evaluation. Checked .at on fixed/owning arrays and strings supports negative offsets from the end; string .read remains nonnegative-only. Both return owning {ok,value} records with zero values on misses, without deliberate traps. All eight fixed-width integer index families are checked, including signed minima and unsigned maxima; normalization avoids negating a signed minimum. Copyable nested values and nullable function payloads retain automatic value semantics. Declared method extensions and record/class field/getter behavior are preserved. Numeric fixed-array at is accepted by the freestanding driver only with existing array/record budgets; hosted inputs remain rejected. Dynamic selectors, mutable builtin lengths, noninteger indices, saved/optional/explicit-type builtin calls and resource-bearing payloads remain unsupported."

func connectCPPSourceSequenceAccess(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "strings", "maps", "methods", "aggregates", "direct-functions", "portable-generics", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += cppSequenceAccessScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/collection_access.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/call_expressions.hpp", "frontend/cpp/bound_methods.cpp")
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/sourcecompiler/freestanding.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/sequence_access_test.go", "TestCPPFrontendSequenceAccess"})
		switch rows[i].ID {
		case "arrays", "slices", "strings", "maps", "methods", "portable-generics":
			rows[i].Scope += " Copyable arrays and byte strings support atOr/readOr, and Maps support getOr. These operations return an exactly typed fallback on a miss and evaluate operands once in source order. Tests compare results with handwritten C++."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/collection_fallback_test.go", "TestCPPFrontendCollectionFallback"})
		}
	}
}
