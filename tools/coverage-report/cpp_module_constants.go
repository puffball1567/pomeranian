package main

func connectCPPSourceModuleConstants(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "global-initialization", "source-module-imports":
			rows[i].Scope += " Explicitly typed export const declarations publish folded integer, boolean, byte-string and fixed aggregate values to named relative source imports. Aliases, imported-derived constants, named array extents, defaults and canonical diamond graphs compose while private declarations remain isolated. Constants disappear before runtime KIR functions/storage and may be used privately behind scalar C++/C wrappers or in bounded scalar freestanding code. Source publication does not create native variable exports; stdin-only constant publication, C ABI constants and runtime initializers are rejected."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_modules.cpp", "frontend/cpp/module_resolution.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/library_exports.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/module_exports_test.go", "TestCPPFrontendModuleConstants"})
			switch rows[i].ID {
			case "constants":
				rows[i].Remaining = "Callable constants, callback-based constant evaluation, re-exports, native public constant storage and general compile-time function/layout evaluation."
			case "global-initialization":
				rows[i].Remaining = "Runtime-initialized or mutable globals, runtime cross-module initialization ordering, resource-bearing globals, native exported variables and constant function/layout evaluation."
			case "source-module-imports":
				rows[i].Remaining = "Imported type aliases, re-exports, dependency value classes/methods, public dependency-library contracts, external package imports, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
