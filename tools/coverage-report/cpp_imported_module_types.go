package main

func connectCPPSourceImportedModuleTypes(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "named-types", "source-module-imports":
			rows[i].Scope += " Source export type declarations, ordinary mixed named imports and import type clauses carry concrete transparent aliases across files. Local/export-from clauses forward aliases with checked single-namespace visibility and collisions. Defining-module constants determine array extents before import; imported scalar aliases also support explicit conversions and constant-bound expressions. Scalars, strings, fixed arrays, structural records, callback signatures and accepted Array/Map shapes retain ordinary checked KIR types without runtime type objects, alias wrappers or native public alias identity. Type-only imports reject value exports. Requested type candidates are discarded after publication; graph declaration limits include aliases. General owning/reference/source-class and generic/recursive aliases remain outside this structural profile; scoped native enums and standalone native owners have a separate publication profile."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_type_exports.cpp", "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_exports.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/parser.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/imported_module_types_test.go", "TestCPPFrontendImportedModuleTypes"})
			if rows[i].ID == "named-types" {
				rows[i].Remaining = "Native C++ nominal ABI identity, generic/local/recursive aliases and resource/reference/native/class alias publication contracts."
			} else {
				rows[i].Remaining = "Wildcard/default/namespace exports and imports, type export-list syntax, resource/nominal/generic/recursive alias contracts, generic/overloaded/method/native-binding publication, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
