package main

const cppDefaultAliasScope = " Immutable const bindings retain checked source-function default adapters through alias chains, direct/parenthesized calls, named/local functions, selected exact overloads and module references. Lexical generic arguments and immutable captured environments survive nested alias calls. Defaults run at omitted-argument invocation only, after supplied operands, never at alias creation; compiler-resolved function identity is not redirected by later lexical shadows or a same-named parameter in its generated adapter. Runtime pointers, mutable bindings, dynamic selections, containers and returned callbacks retain full-arity requirements. Proved immutable source identities also retain defaults in supported optional calls. No new KIR opcode, runtime default metadata, closure allocation or manual lifetime is added."

func connectCPPDefaultAliases(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "direct-functions", "closures-function-values", "portable-generics", "source-module-imports", "arrays", "slices":
		default:
			continue
		}
		rows[i].Scope += cppDefaultAliasScope
		rows[i].Scope += " A 512-pair twelve-type handwritten-Go matrix compares five complete owning arrays, twelve complete fixed rows and four scalar observations, preserving exact floating representations and string bytes. Named/local/generic aliases, namespace/re-export paths, callbacks, phantom type parameters, empty overrides and independent owning changes are exercised; 128 effect rows cover six values and default/explicit/void/nested call order."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/callable_defaults.cpp", "frontend/cpp/check.cpp", "frontend/cpp/capture_environments.cpp", "frontend/cpp/default_parameters.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/default_alias_test.go", "TestCPPFrontendDefaultAliases"})
	}
}
