package main

const cppLocalClassAliasScope = " Lexical local class aliases qualify static methods, getters and readonly constants through dot/string-literal keys. Exact overloads, ordinary function values, defaults, optional invocation and capture-free/captured arrows reuse existing checks. Alias-qualified constants also determine fixed-array and stringToBytes extents, with inner alias shadowing/restoration and no runtime shape dependency. A pending inner definition masks its outer type/qualifier while preserving the separate module-constant namespace. Runtime class-qualifier/value-binding conflicts reject explicitly, including hoisted arrows and temporal dead zones. Local qualifier metadata erases before KIR; no new runtime operation or class ABI identity is introduced."

func connectCPPSourceLocalClassAliases(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "named-types", "methods", "constants", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppLocalClassAliasScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/local_type_aliases.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/class_static_methods.cpp", "frontend/cpp/class_static_getters.cpp", "frontend/cpp/local_arrows.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/local_class_alias_test.go", "TestCPPFrontendLocalClassAliases"})
	}
}
