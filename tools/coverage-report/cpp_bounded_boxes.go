package main

func cppBoundedBoxesCapability() backendCapability {
	row := implementedBackend("cpp-bounded-memory", "Build-configured capacity/allocation limits for KIR resources without user manual release.", syntaxPartial,
		"Build-configured boxSlots metadata sizes one private fixed scalar-owner pool per generated artifact. BoundedBox<T>/tryBox supports boolean, eight integer widths, float32, float64 and scoped native enum payloads sharing a quota, including zero capacity, absence checks, checked snapshots and in-place updates. Moves, returned owners, replacement and scope/early-return destruction transfer/release slots automatically. The pool uses fixed byte storage and lock-free atomic claims, with no heap allocation or reference counter; exhaustion is an ordinary absent owner.",
		"This bounds only the optional scalar pool, not regular Box, strings, collections, native resources, total heap/stack/process bytes or other generated artifacts. No freestanding/target-placement/WCET proof, general resource budgets, owner aggregates/callbacks/references or public owner ABI. Allocation scans at most the configured slot count; lock-free is not wait-free.", syntaxUnsupported,
		backendEvidence{"kir/bounded_boxes_test.go", "TestBoundedBoxesValidation"},
		backendEvidence{"kir/bounded_boxes_test.go", "TestBoundedBoxesRejections"},
		backendEvidence{"internal/sourcecompiler/bounded_boxes_test.go", "TestBoundedBoxBuildOptions"},
		backendEvidence{"internal/sourcecompiler/bounded_boxes_test.go", "TestBoundedBoxFrontendMetadataValidation"},
		backendEvidence{"internal/sourcecli/bounded_boxes_test.go", "TestBoundedBoxCapacityFlag"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_test.go", "TestCPPFrontendBoundedBoxesDifferential"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_test.go", "TestCPPFrontendBoundedBoxesPayloadWidths"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_integration_test.go", "TestCPPFrontendBoundedBoxesModules"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_integration_test.go", "TestCPPFrontendBoundedBoxesLibrary"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_integration_test.go", "TestCPPFrontendBoundedBoxesNoHeap"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_validation_test.go", "TestCPPFrontendBoundedBoxesRejections"},
		backendEvidence{"internal/cppfrontendtest/bounded_boxes_validation_test.go", "TestCPPFrontendBoundedBoxesCompilerMemory"},
		backendEvidence{"internal/cppfrontendtest/floating_owners_test.go", "TestCPPFrontendFloatingOwners"})
	row.Evidence = append(row.Evidence, cppEnumLifetimeEvidence()...)
	row.Implementation = []string{"kir/bounded_boxes.go", "kir/ownership.go", "kir/ownership_effects.go", "kir/ownership_validate.go", "kir/emit_cpp.go", "internal/sourcecompiler/bounded_boxes.go", "internal/sourcecompiler/driver.go", "internal/sourcecli/cli.go"}
	return row
}

func connectCPPSourceBoundedBoxes(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-bounded-memory" {
			continue
		}
		row := cppBoundedBoxesCapability()
		row.SourceStatus = syntaxPartial
		row.Implementation = []string{"frontend/cpp/bounded_boxes.cpp", "frontend/cpp/bounded_boxes.hpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/owned_values.cpp", "internal/sourcecompiler/bounded_boxes.go", "internal/sourcecompiler/driver.go", "internal/sourcecli/cli.go"}
		row.Evidence = row.Evidence[5:]
		rows[i] = row
	}
}
