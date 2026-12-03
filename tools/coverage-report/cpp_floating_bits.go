package main

const cppFloatingBitsScope = " Same-width float32/float64, signed/unsigned integer and fixed-byte-array bitCast preserves native bit patterns without numeric conversion; explicit LE/BE transport composes through integer bits. Type-only sizeOf/alignOf and nested offsetOf accept floating scalars, arrays and records and retain the IEEE target guard even without a runtime floating operand."

func cppFloatingBitsEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/floating_bits_test.go", "TestCPPFrontendFloatingBitsDifferential"},
		{"internal/cppfrontendtest/floating_bits_integration_test.go", "TestCPPFrontendFloatingBitsModules"},
		{"internal/cppfrontendtest/floating_bits_integration_test.go", "TestCPPFrontendFloatingBitsLibrary"},
		{"internal/cppfrontendtest/floating_bits_validation_test.go", "TestCPPFrontendFloatingBitsCompilerMemory"},
		{"internal/cppfrontendtest/floating_bits_validation_test.go", "TestCPPFrontendFloatingBitsRejectsUnrelatedShapes"},
	}
}

func connectCPPSourceFloatingBits(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "floating-point" && rows[i].ID != "numeric-operations" && rows[i].ID != "cpp-low-level-memory" {
			continue
		}
		rows[i].Scope += cppFloatingBitsScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/layout_queries.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppFloatingBitsEvidence()...)
	}
}
