package main

const cppSavedRestFunctionScope = " Inferred immutable const bindings can retain a single ordinary/static source rest function with resolved explicit/default generic arguments and no runtime environment. Aliases, permitted immutable nested captures, ordinary/parenthesized calls and void optional calls reuse source rest packing and definition-site default adapters. Named/default/namespace imports, forwarding aliases and star diamonds retain declaration identity. Class aliases and literal static keys retain runtime-qualifier shadow checks; getter-produced function pointers keep ordinary runtime rules. Plain Array function annotations, mutable storage, escaping callbacks and direct collection-callback use remain rejected; explicit spread adapters compose with collection algorithms. Overload-group rest references, global saved bindings, general rest function pointers, broader ownership signatures and bounded/freestanding packing remain unsupported. No KIR opcode, runtime dispatch or manual memory policy is added."

func connectCPPSourceSavedRestFunctions(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "methods", "portable-generics", "closures-function-values", "variadics", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppSavedRestFunctionScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/saved_rest_functions.cpp", "frontend/cpp/check.cpp", "frontend/cpp/class_static_getters.cpp", "frontend/cpp/generic_function_values.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/callable_defaults.cpp", "frontend/cpp/optional_source_calls.cpp", "frontend/cpp/capture_lower.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/saved_rest_functions_test.go", "TestCPPFrontendSavedRestFunctions"})
	}
}
