package main

import "strings"

func connectCPPSourceModuleGenerics(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "variadics", "source-module-imports":
			rows[i].Scope += " Source files can publish ordinary named generic functions through direct export, local lists and named default declarations/references. Named/default/namespace imports, alias forwarding, explicit export-from and star diamonds retain original definitions, type parameters, constraints and definition-site default adapters. Explicit/inferred calls, generic forwarding/recursion, fixed/dynamic-array shapes, trailing defaults and rest/spread calls use the existing checked KIR and C++ templates, without runtime type dictionaries or manual memory operations. Root generic exports are source-only; concrete wrappers remain required for native C++/C APIs. Concrete generic references can be used as function values; generic arrows/members/type aliases and unresolved-generic freestanding output remain unsupported."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/source_exports.cpp", "frontend/cpp/source_modules.cpp", "frontend/cpp/source_module_bindings.cpp", "frontend/cpp/default_parameters.cpp", "frontend/cpp/source_module_visibility.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_module_generics_test.go", "TestCPPFrontendModuleGenerics"})
			if rows[i].ID == "source-module-imports" {
				rows[i].Remaining = "Namespace exports/first-class namespace objects and lexical namespace shadowing, arbitrary-expression/class/anonymous-generic/overloaded default publication, resource/nominal/generic/recursive alias contracts, overloaded/method/native-binding publication, native public templates, dependency classes/methods, public dependency-library contracts, external packages, runtime global initialization and relocation-independent build manifests."
			}
			if rows[i].ID == "portable-generics" {
				rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "exports/methods", "native public templates/methods")
			}
		}
	}
}
