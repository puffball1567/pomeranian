package main

import "strings"

const cppModuleExtensionScope = " Source extension methods can be published/imported through named/default aliases, local forwarding, named export-from and star diamonds. Definition identities remain distinct across same-spelled methods in different files. Source property names and a private resolved lookup preserve field/getter precedence, lexical shadowing, immutable saved references, generic/default type arguments, rest packs and optional direct calls. Nongeneric overload groups retain fixed/rest selection and imported default adapters. Namespace single-declaration calls use explicit receiver arguments; namespace imports do not implicitly install unqualified member selectors. Defining-file private helpers/defaults remain private and caller aliases cannot retarget them. Source extension publication creates no native API; concrete ordinary wrappers provide C++/C ABI interfaces. Imported value classes, generic overload groups, escaping/mutable closures, first-class rest values and broader ownership signatures remain unsupported."

func connectCPPSourceModuleExtensions(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "source-module-imports", "direct-functions", "methods", "portable-generics", "closures-function-values", "variadics":
		default:
			continue
		}
		rows[i].Scope += cppModuleExtensionScope
		if rows[i].ID == "source-module-imports" {
			rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "dependency classes/methods", "dependency classes")
			rows[i].Remaining = strings.ReplaceAll(rows[i].Remaining, "method/native-binding publication", "native-binding publication")
		}
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_modules.cpp", "frontend/cpp/source_module_bindings.cpp", "frontend/cpp/source_module_visibility.cpp", "frontend/cpp/source_exports.cpp", "frontend/cpp/source_overloads.cpp", "frontend/cpp/method_overloads.cpp", "frontend/cpp/bound_methods.cpp", "frontend/cpp/optional_source_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/module_extension_test.go", "TestCPPFrontendModuleExtensions"})
	}
}
