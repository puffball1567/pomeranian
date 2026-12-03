package main

const cppCallbackProofScope = " Immutable callable bindings retain non-null evidence through aliases, non-null conditional/coalesced initializers and checked value captures, including flattened nested callable environments and their default adapters. Collection callbacks keep the actual saved pointer; existing KIR coalescing with a pure checked reference supplies the independent backend proof without replaying initializer effects or substituting the reference for a selected value. Ordinary pointer storage/returns and alias identity remain intact. Mutable/unknown/possibly-null values still need an explicit fallback; signatures, recursive copy bounds, TDZ and nonescaping capture rules are unchanged. No new opcode, trusted non-null assertion, runtime closure object or manual lifetime is added."

func connectCPPCallbackProofs(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "closures-function-values", "portable-generics", "aggregates", "direct-functions":
		default:
			continue
		}
		rows[i].Scope += cppCallbackProofScope
		rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares eleven full arrays, six scalar results and five metrics across filter/map/flatMap/folds/searches/sorts, plus a separate native original/copied pointer-identity check. Generic/module/nested-capture paths and exact floating/string representations are retained. Repeated effect rows check initializer-once behavior, selected pointers distinct from proof references, callback defaults/overrides and void visitation."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/callable_proofs.cpp", "frontend/cpp/check.cpp", "frontend/cpp/capture_lower.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/dynamic_algorithms.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/callback_proofs_test.go", "TestCPPFrontendCallbackProofs"})
	}
}
