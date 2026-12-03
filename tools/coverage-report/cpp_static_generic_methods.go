package main

const cppStaticGenericMethodScope = " Source static methods declare type parameters with ordinary constraints and defaults. Class/local-alias dot and literal-key calls preserve explicit/partial type arguments, inference, recursive calls, trailing value defaults and generic optional calls. Specialized or context-selected immutable function references retain lexical identity/default provenance; nested and immediate arrows preserve enclosing type arguments. Balanced method-header tokens retain nested container/function defaults, and semicolon-free fields recognize following generic methods. Type-parameter/class-qualifier conflicts reject rather than silently selecting a class. Class generics, generic overload groups, generic getters, public nominal class templates and imported source classes remain outside this scope. Private ordinary generic functions represent static methods in KIR; no receiver, runtime type dictionary, class ABI change or manual memory interface is added."

func connectCPPSourceStaticGenericMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "methods", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppStaticGenericMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_generic_methods.cpp", "frontend/cpp/class_generic_methods.hpp", "frontend/cpp/classes.cpp", "frontend/cpp/class_static_methods.cpp", "frontend/cpp/class_static_getters.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/static_generic_test.go", "TestCPPFrontendStaticGenericMethods"})
	}
}
