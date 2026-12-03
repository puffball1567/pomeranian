package main

const cppClassSetterScope = " Value classes support instance setter properties with one concrete parameter, optional void annotation and matching optional getters. Direct writes to mutable class bindings call a private value-replacement function; bare returns complete the replacement and copied values/bound methods retain their prior snapshots. Setter bodies may update writable fields and call other setters, while ordinary methods/getters stay read-only. Source handling covers typed primitives, owning strings/arrays/records/callables, inferred Box and bounded-owner parameter modes, handled internal errors and copyable receiver storage. Matching readable properties support integer arithmetic/bit/shift compound assignment, float/complex arithmetic and string concatenation; numeric prefix/postfix increment/decrement statements reuse ordinary field-update rules. A reached compound update evaluates its getter, RHS and setter once in that order. Writable record, positional-tuple and fixed-array prefixes stage indices once, update an independent receiver snapshot and write it back to the checked original path. Readonly prefixes, dynamic-array indexing and mutable getter-result traversal remain rejected; owned sibling fields remain stably borrowed and separate owner arguments retain ordinary consume proofs; named-record partial moves remain rejected. Getter/setter mismatches, readonly writes, explicit this rebinding, setter method values/calls, writes through getter results, update expressions and escaping setter errors remain rejected."

func cppClassSetterEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/class_setters_test.go", "TestCPPFrontendClassSetters"},
		{"internal/cppfrontendtest/class_setters_validation_test.go", "TestCPPFrontendClassSetterShapes"},
		{"internal/cppfrontendtest/class_setters_validation_test.go", "TestCPPFrontendClassSetterRejections"},
		{"internal/cppfrontendtest/class_setters_validation_test.go", "TestCPPFrontendClassSetterCompilerMemory"},
		{"internal/cppfrontendtest/class_setters_allocations_test.go", "TestCPPFrontendClassSetterAllocations"},
		{"internal/cppfrontendtest/setter_updates_test.go", "TestCPPFrontendSetterUpdates"},
		{"internal/cppfrontendtest/setter_updates_validation_test.go", "TestCPPFrontendSetterUpdateShapes"},
		{"internal/cppfrontendtest/setter_updates_validation_test.go", "TestCPPFrontendSetterUpdateRejections"},
		{"internal/cppfrontendtest/setter_updates_validation_test.go", "TestCPPFrontendSetterUpdateCompilerMemory"},
		{"internal/cppfrontendtest/setter_updates_allocations_test.go", "TestCPPFrontendSetterUpdateAllocations"},
		{"internal/cppfrontendtest/nested_setter_00_preflight_test.go", "TestCPPFrontendNestedSetterPreflight"},
		{"internal/cppfrontendtest/nested_setter_test.go", "TestCPPFrontendNestedSetters"},
		{"internal/cppfrontendtest/nested_setter_validation_test.go", "TestCPPFrontendNestedSetterShapes"},
		{"internal/cppfrontendtest/nested_setter_validation_test.go", "TestCPPFrontendNestedSetterRejections"},
		{"internal/cppfrontendtest/nested_setter_validation_test.go", "TestCPPFrontendNestedSetterCompilerMemory"},
		{"internal/cppfrontendtest/nested_setter_allocations_test.go", "TestCPPFrontendNestedSetterAllocations"},
	}
}
func connectCPPSourceClassSetters(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "classes", "named-types", "aggregates", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += cppClassSetterScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/class_setters.cpp", "frontend/cpp/class_setters.hpp", "frontend/cpp/nested_class_setters.cpp", "frontend/cpp/nested_class_setters.hpp", "frontend/cpp/classes.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppClassSetterEvidence()...)
	}
}
