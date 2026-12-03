package main

const cppEnumLifetimeScope = " Standalone shared/weak/bounded handle type aliases can be exported and imported between source modules without widening aggregate or callable storage. Scoped native enums also support immutable SharedBox/WeakBox and build-sized BoundedBox storage across all eight fixed underlying integer widths. Strong copies, weak identity/expiration, parameter rebinding, checked zero snapshots, shared allocation rejection, bounded exhaustion, moves, replacement and cross-representation slot reuse preserve nominal identity and automatic cleanup. Shared allocations remain hosted and unbounded by boxSlots; the bounded pool adds no heap allocation or reference counting."

func cppEnumLifetimeEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_lifetimes_test.go", "TestCPPFrontendEnumLifetimes"},
		{"internal/cppfrontendtest/enum_lifetimes_validation_test.go", "TestCPPFrontendEnumLifetimeShapes"},
		{"internal/cppfrontendtest/enum_lifetimes_validation_test.go", "TestCPPFrontendEnumLifetimeRejections"},
		{"internal/cppfrontendtest/enum_lifetimes_validation_test.go", "TestCPPFrontendEnumLifetimeCompilerMemory"},
		{"internal/cppfrontendtest/enum_lifetimes_allocations_test.go", "TestCPPFrontendEnumLifetimeAllocations"},
	}
}

func connectCPPSourceEnumLifetimes(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "named-types", "shared-weak-references", "cpp-bounded-memory", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppEnumLifetimeScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/shared_boxes.cpp", "frontend/cpp/bounded_boxes.cpp", "frontend/cpp/source_type_exports.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppEnumLifetimeEvidence()...)
	}
}
