package main

const cppConstructorSwitchEffectsScope = " Constructor initialization leaves retain effect-only switches, including optional defaults, lazy case search, conditional break, nested switches/loops, labeled loop jumps, initialized-field updates, deferred lexical cleanup and fresh local owner operations. Switch effects keep the original AST instead of expanding case suffixes. Break requires an enclosing loop or switch; continue requires an enclosing loop. No effect path may first-initialize fields; partial-object reads, escaping locals, invalid labels, readonly writes and consumed-owner reads remain rejected. Existing capture, completion, source-error and resource profiles are unchanged."

func cppConstructorSwitchEffectsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/constructor_switch_effects_test.go", "TestCPPFrontendConstructorSwitchEffects"},
		{"internal/cppfrontendtest/constructor_switch_effects_test.go", "TestCPPFrontendConstructorSwitchEffectsStandalone"},
		{"internal/cppfrontendtest/constructor_switch_effects_reference_test.go", "TestCPPFrontendConstructorSwitchEffectsReference"},
		{"internal/cppfrontendtest/constructor_switch_effects_validation_test.go", "TestCPPFrontendConstructorSwitchEffectsShapes"},
		{"internal/cppfrontendtest/constructor_switch_effects_validation_test.go", "TestCPPFrontendConstructorSwitchEffectsRejections"},
		{"internal/cppfrontendtest/constructor_switch_effects_validation_test.go", "TestCPPFrontendConstructorSwitchEffectsCompilerMemory"},
		{"internal/cppfrontendtest/constructor_switch_effects_validation_test.go", "TestCPPFrontendConstructorSwitchEffectsOwnershipRejection"},
		{"internal/cppfrontendtest/constructor_switch_effects_integration_test.go", "TestCPPFrontendConstructorSwitchEffectsCLI"},
		{"internal/cppfrontendtest/constructor_switch_effects_integration_test.go", "TestCPPFrontendConstructorSwitchEffectsLibrary"},
	}
}
func connectCPPSourceConstructorSwitchEffects(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "direct-functions", "automatic-ownership", "switches", "while-loops", "for-loops", "loop-jumps", "deferred-cleanup":
		default:
			continue
		}
		rows[i].Scope += cppConstructorSwitchEffectsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_initialization_effects.cpp", "frontend/cpp/class_initialization_effects.hpp", "frontend/cpp/class_initialization_leaves.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppConstructorSwitchEffectsEvidence()...)
	}
}
