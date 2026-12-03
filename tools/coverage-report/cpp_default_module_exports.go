package main

func connectCPPSourceDefaultModuleExports(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "named-types", "source-module-imports":
			rows[i].Scope += " Default source publication accepts declaration references, named/anonymous functions and typed anonymous arrows. Default, named-default and combined imports retain defining-module constants, defaults and callable signatures; typed lists/default imports carry concrete aliases. Anonymous declarations receive collision-free private names. Named re-exports can forward default, while both star forms omit it. Record-parameter/result component functions use ordinary checked calls and automatic value cleanup, without native public aliases or runtime wrappers."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_default_exports.cpp", "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_exports.cpp", "frontend/cpp/source_wildcard_exports.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/default_module_exports_test.go", "TestCPPFrontendDefaultModuleExports"})
			if rows[i].ID == "source-module-imports" {
				rows[i].Remaining = "Namespace exports/imports, arbitrary-expression/class/generic/overloaded default publication, resource/nominal/generic/recursive alias contracts, generic/overloaded/method/native-binding publication, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
