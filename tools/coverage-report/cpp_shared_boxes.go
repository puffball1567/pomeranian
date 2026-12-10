package main

func cppSharedBoxSourceEvidence() []backendEvidence {
	return append([]backendEvidence{
		{"internal/cppfrontendtest/floating_owners_test.go", "TestCPPFrontendFloatingOwners"},
		{"internal/cppfrontendtest/shared_controls_test.go", "TestCPPFrontendSharedControls"},
		{"internal/cppfrontendtest/shared_boxes_test.go", "TestCPPFrontendSharedBoxesDifferential"},
		{"internal/cppfrontendtest/shared_boxes_test.go", "TestCPPFrontendSharedBoxesPayloadWidths"},
		{"internal/cppfrontendtest/shared_boxes_integration_test.go", "TestCPPFrontendSharedBoxesModules"},
		{"internal/cppfrontendtest/shared_boxes_integration_test.go", "TestCPPFrontendSharedBoxesLibrary"},
		{"internal/cppfrontendtest/shared_boxes_allocation_test.go", "TestCPPFrontendSharedBoxesAllocation"},
		{"internal/cppfrontendtest/shared_boxes_validation_test.go", "TestCPPFrontendSharedBoxesRejections"},
		{"internal/cppfrontendtest/shared_boxes_validation_test.go", "TestCPPFrontendSharedBoxesCompilerMemory"},
	}, cppEnumLifetimeEvidence()...)
}

const cppSharedBoxScope = "Automatically shared immutable integer/boolean/float32/float64/scoped-native-enum SharedBox<T> and WeakBox<T> handles. Nullable construction, strong/weak copies, identity comparisons (including distinct expired control blocks), checked scalar snapshots, automatic last-strong/last-weak cleanup, read-borrowed and rebound value parameters, returned shared aliases/expired observers, lexical scopes, if/else, conditional copies and checked loop/switch control lifetimes compose. Scalar-only payloads structurally prevent strong cycles. Generated read/identity/function seams carry Koichiro borrow contracts; actual source allocation, aliases, expiration, module imports and private ownership behind scalar library APIs are tested against a handwritten Go logical-lifetime model with native memory checks."
const cppSharedBoxRemaining = "General graph/aggregate payloads and cycle collection, shared mutable state, owner aggregate/container storage, shared callbacks/captures/generic specializations, native/public owner ABI and bounded/freestanding shared allocation profiles. Reference counting is opt-in through these types, not a default cost or a hard-real-time guarantee."

func connectCPPBackendSharedBoxes(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "shared-weak-references" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
		rows[i].Scope = cppSharedBoxScope
		rows[i].Remaining = "Retained Kinmokusei bridge/Go emission; " + cppSharedBoxRemaining
		rows[i].Implementation = []string{"kir/shared_boxes.go", "kir/control_values.go", "kir/owned.go", "kir/ownership.go", "kir/validate_expression.go", "kir/validate.go", "kir/emit_cpp.go", "kir/emit_cpp_expression.go", "kir/foreign_effects.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/shared_boxes_test.go", "TestSharedBoxesValidationAndEmission"}, {"kir/shared_boxes_test.go", "TestSharedBoxesRejections"}, {"kir/shared_boxes_koichiro_test.go", "TestSharedBoxesKoichiro"}}, cppSharedBoxSourceEvidence()...)
	}
}

func connectCPPSourceSharedBoxes(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "shared-weak-references" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope, rows[i].Remaining = cppSharedBoxScope, cppSharedBoxRemaining
		rows[i].Implementation = []string{"frontend/cpp/shared_boxes.cpp", "frontend/cpp/shared_boxes.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/function_types.cpp", "frontend/cpp/records.cpp", "frontend/cpp/capture_environments.cpp"}
		rows[i].Evidence = cppSharedBoxSourceEvidence()
	}
}
