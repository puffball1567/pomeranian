package main

const cppSavedRestMethodScope = " Inferred immutable const bindings can retain a single rest instance/extension method, its concrete type arguments and a one-time receiver snapshot. Const aliases, permitted immutable nested captures, ordinary/parenthesized calls and void optional calls restore the selected source target before ordinary rest packing and default adapters. Relative named/default imports and re-exports preserve definition-site helpers and selected identity. Scalar/string/Array values retain independent automatic storage. Plain fixed-function annotations do not describe rest syntax and are rejected for these saved bindings. Escaping callbacks, mutable callable storage, rest overload-group references, general rest function pointers, broader ownership signatures and bounded rest storage remain unsupported. No new KIR opcode, runtime callable allocation or manual lifetime operation is introduced."

func connectCPPSourceSavedRestMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "methods", "portable-generics", "closures-function-values", "variadics", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppSavedRestMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/bound_methods.cpp", "frontend/cpp/callable_defaults.cpp", "frontend/cpp/optional_source_calls.cpp", "frontend/cpp/capture_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/saved_rest_methods_test.go", "TestCPPFrontendSavedRestMethods"})
	}
}
