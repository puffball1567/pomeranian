package main

const cppModuleArrowScope = " Module-level const arrows may declare generic parameters and use existing bounds, type defaults, value defaults, recursion, typed function references and source import/reexport resolution. Anonymous default generic arrows and anonymous default generic function declarations receive collision-free private names. Named and arrow forms produce identical canonical KIR for equivalent bodies; no new IR node or runtime callable object is introduced. A 64-pair twelve-type handwritten-Go matrix compares four complete owning arrays, twelve complete scalar values and equality per family, preserving floating bits, string bytes and independent snapshots. Local arrows may inherit lexical parameters but cannot declare a new generic parameter list; C/native template ABI and escaping/mutable/resource captures remain excluded."

func cppModuleArrowEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/module_arrows_library_test.go", "TestCPPFrontendModuleArrowsLibrary"},
		{"internal/cppfrontendtest/module_arrows_library_test.go", "TestCPPFrontendModuleArrowsBoundaries"},
		{"internal/cppfrontendtest/module_arrows_test.go", "TestCPPFrontendModuleArrows"},
		{"internal/cppfrontendtest/module_arrows_integration_test.go", "TestCPPFrontendModuleArrowsCLI"},
		{"internal/cppfrontendtest/module_arrows_integration_test.go", "TestCPPFrontendModuleArrowsEquivalentIR"},
		{"internal/cppfrontendtest/module_arrows_integration_test.go", "TestCPPFrontendModuleArrowsLegacyDeclarations"},
		{"internal/cppfrontendtest/module_arrows_integration_test.go", "TestCPPFrontendModuleArrowsSelectionRegression"},
		{"internal/cppfrontendtest/module_arrows_validation_test.go", "TestCPPFrontendModuleArrowsRejections"},
		{"internal/cppfrontendtest/module_arrows_validation_test.go", "TestCPPFrontendModuleArrowsCompilerMemory"},
	}
}
func connectCPPSourceModuleArrows(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "direct-functions", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppModuleArrowScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/parser.cpp", "frontend/cpp/source_default_exports.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppModuleArrowEvidence()...)
	}
}
