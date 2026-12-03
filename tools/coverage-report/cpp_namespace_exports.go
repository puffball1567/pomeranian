package main

func connectCPPSourceNamespaceExports(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "named-types", "source-module-imports":
			rows[i].Scope += " Source export * as Name clauses publish immutable compiler-only namespace views. Named/default imports, local/default publication, explicit forwarding and star diamonds preserve namespace identity; qualified nested paths resolve public functions, overload groups, generics, constants and concrete types without runtime namespace objects or new KIR operations. Type-only namespace export/import/list/star forwarding filters values before publication and cannot widen them through a later ordinary alias. Data projections stop at a resolved public leaf, while aliases/conversions/bounds accept nested type paths. Views contain at most 4096 leaves and qualified paths at most 32 members; existing total import-binding and graph limits still apply. Namespace roots, including generic parameter bindings, cannot be shadowed in this profile."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_namespace_exports.cpp", "frontend/cpp/source_namespaces.cpp", "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_namespace_exports_test.go", "TestCPPFrontendNamespaceExports"})
			if rows[i].ID == "source-module-imports" {
				rows[i].Remaining = "First-class namespace values, computed namespace access and lexical namespace shadowing, arbitrary-expression/class/anonymous-generic default publication, resource/nominal/generic/recursive alias contracts, generic/rest overload groups, method/native-binding publication, native public templates/overload interfaces, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
