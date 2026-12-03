package main

const cppIntegerSafeScope = " Fixed-width signed/unsigned integers and integer-constrained generics support tryDiv/tryRem/tryNeg/tryAbs checked {ok,value} results and saturatingNeg/saturatingAbs scalar results. Failures return zero, without evaluating zero divisors or signed-minimum/-1 machine operations; remainder for minimum/-1 succeeds with zero. Negation/absolute-value bounds are checked before signed negation, with saturation to representable limits. Inputs stage once in source order, and normal function shadowing is preserved. Concrete/generic aggregate results, callback composition and a nonallocating audited freestanding core are connected. Floating values, unconstrained type parameters, saved intrinsic references and explicit intrinsic type arguments remain rejected. Existing overflow-flag arithmetic retains its distinct contract."

func connectCPPSourceIntegerSafe(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "portable-generics", "aggregates", "direct-functions", "closures-function-values", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += cppIntegerSafeScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/integer_safe.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/call_expressions.hpp")
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/sourcecompiler/freestanding.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/integer_safe_test.go", "TestCPPFrontendIntegerSafe"})
	}
}
