package main

func connectCPPSourceNamespaceImports(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "named-types", "source-module-imports":
			rows[i].Scope += " Source namespace imports resolve qualified public functions, function values, constants and concrete types at compile time, including default members, combined default/namespace imports and type-only namespace imports. Qualified numeric/complex conversions and constant array bounds use the same imported aliases as named selections. Hygienic private bindings preserve defining-module identity and automatic value cleanup without a runtime namespace object or new KIR operation. Namespace roots cannot be shadowed in this profile; private/missing members, type-only value access, computed namespace access and namespace value escapes reject. Imports share the existing clause budget and admit at most 4096 qualified member bindings per importing module."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_namespaces.cpp", "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/parser.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_namespace_imports_test.go", "TestCPPFrontendNamespaceImports"})
			if rows[i].ID == "source-module-imports" {
				rows[i].Remaining = "Namespace exports/first-class namespace objects and lexical namespace shadowing, arbitrary-expression/class/generic/overloaded default publication, resource/nominal/generic/recursive alias contracts, generic/overloaded/method/native-binding publication, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
