package main

const cppInstanceGenericMethodScope = " Nongeneric source value classes declare generic read-only instance methods. Dot/literal-key direct calls retain inferred, explicit/partial/default type arguments, dependent value defaults and recursion. Const bound references specialize through explicit types, complete visible callback annotations or declared type defaults, with annotations excluding the receiver; aliases and nested generic arrows retain selected types and independent receiver/Array/Map snapshots. Saved generic methods compose with direct and optional default calls. Invalid explicit types on getters, function-valued fields and local bound aliases reject instead of being erased. Generic classes, generic method overload groups, mutable/escaping receivers, rest references and generic getters remain unsupported. Existing by-value receiver checks and ordinary generic functions provide KIR representation; no new opcode, heap closure object, runtime dictionary or manual lifetime is added."

func connectCPPSourceInstanceGenericMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "portable-generics", "methods", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppInstanceGenericMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_bound_methods.cpp", "frontend/cpp/generic_bound_methods.hpp", "frontend/cpp/class_generic_methods.cpp", "frontend/cpp/classes.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/value_methods.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/class_getters.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/instance_generic_test.go", "TestCPPFrontendInstanceGenericMethods"})
	}
}
