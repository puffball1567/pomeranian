package main

const cppReferenceSelectionScope = " Conditional Ref selection preserves every possible stable Box/record origin through nested choices, null branches, aliases and direct Ref parameters. All possible origins remain lexically frozen while a stored view lives, even with a constant guard; transient choices expose all candidate borrows to enclosing exclusive-use checks. Runtime guards run once and only the selected branch executes; existing private const-pointer descriptors require no allocation/refcount. Scope-ended replacement/move, callback-local views, lazy scalar snapshots, bounded observations and value-only C++/C ABI clients compose across nine payload families. References still cannot escape, rebind, enter containers/captures/generic specializations/native ABI, or consume outer owners across loop backedges."

func connectCPPSourceReferenceSelection(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "blocks-conditionals", "direct-functions", "returns", "aggregates", "local-bindings", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppReferenceSelectionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/ref_selection_test.go", "TestCPPFrontendReferenceSelection"})
	}
}
