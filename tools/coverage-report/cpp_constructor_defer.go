package main

const cppConstructorDeferScope = " Constructor first-initialization leaf groups accept deferred calls as ordinary effects. Registration snapshots, reverse lexical cleanup, default arguments evaluated at invocation, nested branches, braced switch fallthrough, loop break/continue, completing returns and fresh-owner scalar reads compose with existing initialization rules. Partial-object/field reads, mismatched field sets, loop-first initialization, nonvoid or throwing cleanup, owner/reference captures and consumed-owner argument reads remain rejected. No new KIR node, runtime registration list or public class ABI is introduced."

func cppConstructorDeferEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/constructor_defer_test.go", "TestCPPFrontendConstructorDeferEffects"},
		{"internal/cppfrontendtest/constructor_defer_test.go", "TestCPPFrontendConstructorDeferStandalone"},
		{"internal/cppfrontendtest/constructor_defer_reference_test.go", "TestCPPFrontendConstructorDeferReference"},
		{"internal/cppfrontendtest/constructor_defer_validation_test.go", "TestCPPFrontendConstructorDeferShapes"},
		{"internal/cppfrontendtest/constructor_defer_validation_test.go", "TestCPPFrontendConstructorDeferRejections"},
		{"internal/cppfrontendtest/constructor_defer_validation_test.go", "TestCPPFrontendConstructorDeferCompilerMemory"},
		{"internal/cppfrontendtest/constructor_defer_validation_test.go", "TestCPPFrontendConstructorDeferOwnershipRejection"},
		{"internal/cppfrontendtest/constructor_defer_integration_test.go", "TestCPPFrontendConstructorDeferCLI"},
		{"internal/cppfrontendtest/constructor_defer_integration_test.go", "TestCPPFrontendConstructorDeferLibrary"},
	}
}
func connectCPPSourceConstructorDefer(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "direct-functions", "automatic-ownership", "deferred-cleanup":
		default:
			continue
		}
		rows[i].Scope += cppConstructorDeferScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_initialization_leaves.cpp", "frontend/cpp/class_constructors.cpp", "frontend/cpp/deferred_calls.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppConstructorDeferEvidence()...)
	}
}
