package main

const cppOptionalKnownCallScope = " Optional calls to statically known non-generic fixed-arity source callees select exact overloads from arguments and reuse existing default adapters. Named functions, class/local-alias dot or literal-key static methods, immutable selected aliases and noncapturing local arrows retain known default provenance. Supplied arguments run once before left-to-right defaults; the optional expression remains void. Nullable, getter-produced and mutable callables keep their existing full-signature checks and argument suppression. Generic/default-type references retain existing behavior; ambiguous selection, explicit invalid type arguments and unsupported exposed ownership signatures reject. No runtime default dictionary or new KIR opcode is introduced."

func connectCPPSourceOptionalKnownCalls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "methods", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppOptionalKnownCallScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/optional_known_calls.cpp", "frontend/cpp/optional_known_calls.hpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/optional_known_test.go", "TestCPPFrontendOptionalKnownCalls"})
	}
}
