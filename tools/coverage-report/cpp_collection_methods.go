package main

const cppCollectionMethodScope = " Direct dot/literal-key methods on fixed/owning arrays and byte strings reuse existing checked collection intrinsics: 26 core array and nine string spellings, with each operation's established shape/type limits. Array callbacks retain typed results, immutable captures, indexed forms, eager arguments and short-circuit traversal. Method chains and independent owning results preserve one-time receiver snapshots and left-to-right operands. Declared extensions keep priority and strict receiver/shadow/overload checks; class fields/getters retain precedence. Ordinary free/local names do not replace builtin properties. String byte indexing, literal replacement, checked find records, explicit reduce initializers and ordinary floating equality remain unchanged. Builtin method references, optional builtin calls, explicit method type arguments, JS dynamic/Unicode/RegExp behavior and broader ownership signatures remain unsupported. No KIR opcode, runtime method table or manual lifetime policy is added."

func connectCPPSourceCollectionMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "strings", "methods", "direct-functions", "closures-function-values", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppCollectionMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/collection_methods.cpp", "frontend/cpp/value_methods.cpp", "frontend/cpp/call_expressions.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/records.cpp", "frontend/cpp/classes.cpp", "frontend/cpp/class_static_methods.cpp", "frontend/cpp/array_algorithms.cpp", "frontend/cpp/dynamic_collections.cpp", "frontend/cpp/strings.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/collection_methods_test.go", "TestCPPFrontendCollectionMethods"})
	}
}
