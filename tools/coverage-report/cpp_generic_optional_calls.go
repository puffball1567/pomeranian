package main

const cppGenericOptionalCallScope = " Fixed-arity optional calls to known named generics reuse ordinary-call inference, explicit/partial type arguments, declared type defaults, constraints and trailing value-default adapters. Immutable specialized aliases retain selected type arguments and identities across lexical shadows. Local/immediate arrows inside generics preserve enclosing parameters, including body-only parameters, saved callable aliases and immutable record/Array/Map environments. Arguments are checked once and optional results remain void; selected adapters still satisfy ordinary function-value ownership signatures. Relative named/namespace re-exports compose. Mutable/nullable/getter-produced pointers keep full-arity runtime rules; first-class rest references, generic overload groups and escaping/mutable closures remain unsupported. No new KIR opcode or runtime type/default dictionary is introduced."

func connectCPPSourceGenericOptionalCalls(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppGenericOptionalCallScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/optional_generic_calls.cpp", "frontend/cpp/optional_generic_calls.hpp", "frontend/cpp/check.cpp", "frontend/cpp/generic_function_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/generic_optional_test.go", "TestCPPFrontendGenericOptionalCalls"})
	}
}
