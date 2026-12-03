package main

func connectCPPSourceModuleReexports(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "constants", "source-module-imports":
			rows[i].Scope += " Named export-from clauses forward source functions, capture-free function values and typed constants through aliased multi-hop and diamond module graphs, including supported standard modules. Forwarded declarations retain their original identity, defaults and constant type/extent information. These clauses introduce no local binding, runtime wrapper or native public export; private local names may differ from the same-spelled public alias. Missing/private names, duplicate or conflicting public exports, cycles and invalid paths are rejected."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/source_imports.cpp", "frontend/cpp/source_modules.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/module_reexports_test.go", "TestCPPFrontendModuleReexports"})
			if rows[i].ID == "constants" {
				rows[i].Remaining = "Callable constants, callback-based constant evaluation, local export clauses and wildcard exports, native public constant storage and general compile-time function/layout evaluation."
			} else {
				rows[i].Remaining = "Imported type aliases, local export clauses, wildcard/default/namespace exports and imports, dependency value classes/methods, public dependency-library contracts, external package imports, runtime global initialization and relocation-independent build manifests."
			}
		}
	}
}
