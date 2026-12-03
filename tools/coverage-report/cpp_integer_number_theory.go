package main

const cppIntegerNumberTheoryScope = " Integer midpoint computes a nonoverflowing midpoint with odd differences rounded toward the first endpoint. tryGcd/tryLcm return exact checked {ok,value} results for fixed-width signed/unsigned integers and integer-constrained generics, including signed-minimum magnitudes. GCD(0,0) and LCM with a zero operand succeed with zero; unrepresentable nonnegative results fail with zero. Unsigned magnitude/Euclidean arithmetic and pre-multiplication bounds avoid signed absolute-value and product overflow. Typed operands stage once in source order; ordinary source function shadowing remains intact. Aggregate results, callbacks, separate public C++/C ABI wrappers and an audited nonallocating core compose. Floating/pointer midpoint, insufficient constraints, saved intrinsic references and explicit intrinsic type arguments remain rejected; native helper work is outside source loop-entry budgets."

func connectCPPSourceIntegerNumberTheory(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "portable-generics", "aggregates", "direct-functions", "closures-function-values", "cpp-freestanding", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppIntegerNumberTheoryScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/integer_number_theory.cpp", "frontend/cpp/check.cpp", "frontend/cpp/call_expressions.hpp")
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Implementation = append(rows[i].Implementation, "internal/sourcecompiler/freestanding.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/integer_number_theory_test.go", "TestCPPFrontendIntegerNumberTheory"})
	}
}
