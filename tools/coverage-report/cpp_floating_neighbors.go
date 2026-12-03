package main

const cppFloatingNeighborsScope = " Typed copySign, nextAfter, nextUp and nextDown support float32/float64 and floating-constrained generics. Native calls retain exact operand widths and left-to-right single evaluation, including sequential transient owner borrows. IEEE signed zeros, finite/subnormal neighbors and infinities are preserved; NaN results are classified without a payload/sign promise. Aliases, callback wrappers, fixed-array/record results, relative modules and separate public C++/scalar C ABI clients compose without dynamic allocation by these operations. Broader constraints, implicit width changes, saved builtin references and explicit builtin type arguments remain rejected. Floating freestanding profiles, trapping FP environments and errno/fenv portability remain outside this scope."

func connectCPPSourceFloatingNeighbors(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "floating-point", "numeric-operations", "portable-generics", "aggregates", "direct-functions", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFloatingNeighborsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/floating_neighbors.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/floating_neighbors_test.go", "TestCPPFrontendFloatingNeighbors"})
	}
}
