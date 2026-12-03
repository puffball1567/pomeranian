package main

const cppLocalTypeAliasScope = " Function/block-local transparent type aliases resolve in declaration order and erase before checked KIR. Enclosing constrained type parameters compose with local scalar, fixed/owning-array, Map, record, callback and nominal value-class aliases. Nested local scopes restore outer aliases; alias names cannot escape their block. Numeric/complex constructor forms, nominal construction, layout type arguments and module-constant bounds with local numeric conversions reuse ordinary checks. Local alias expansion has per-declaration, per-scope and per-parser budgets; unknown/recursive names, unproved storage, nominal mismatches and hosted values in the strict freestanding profile reject. Formal generic alias declarations, local forward references and shadowing module types/runtime callables/namespaces or enclosing generic parameters remain outside this profile."

func connectCPPSourceLocalTypeAliases(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "named-types", "local-bindings", "portable-generics":
		default:
			continue
		}
		rows[i].Scope += cppLocalTypeAliasScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/local_type_aliases.cpp", "frontend/cpp/local_type_aliases.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/local_type_alias_test.go", "TestCPPFrontendLocalTypeAliases"})
		if rows[i].ID == "named-types" {
			rows[i].Remaining = "Native C++ nominal ABI types, formal generic alias declarations, local forward references and unrestricted module/type-parameter shadowing."
		}
	}
}
