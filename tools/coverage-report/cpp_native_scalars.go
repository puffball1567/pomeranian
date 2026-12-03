package main

const cppNativeScalarScope = " Native class constructors/methods transport all eleven concrete scalar types, including IEEE binary32/binary64. Explicit const-ref arguments borrow independent by-value wrapper snapshots; methods retain separate immutable/exclusive receiver ownership. Discovery signature selectors exclude the receiver while generated catalog modes identify it explicitly. Const-qualified constructor arguments avoid competing mutable-reference overloads. A 64×27 handwritten-Go comparison checks raw floating words, scalar widths, snapshot isolation and three automatically released heap-backed native resources per row, including modules, separate clients and the binding/source CLI. Mutable references and retained argument addresses remain excluded; rvalue snapshot arguments and reference-copy results have separate explicit profiles; no wrapper heap allocation or reference counter is added."

func cppNativeScalarEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/native_scalar_test.go", "TestCPPFrontendNativeScalars"},
		{"internal/cppfrontendtest/native_scalar_integration_test.go", "TestCPPFrontendNativeScalarsModules"},
		{"internal/cppfrontendtest/native_scalar_integration_test.go", "TestCPPFrontendNativeScalarsLibrary"},
		{"internal/cppfrontendtest/native_scalar_integration_test.go", "TestCPPFrontendNativeScalarsCLI"},
		{"internal/cppfrontendtest/native_scalar_validation_test.go", "TestCPPFrontendNativeScalarsRejections"},
		{"internal/cppfrontendtest/native_scalar_validation_test.go", "TestCPPFrontendNativeScalarsCompilerMemory"},
	}
}

func connectCPPSourceNativeScalars(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "cpp-foreign-objects" && rows[i].ID != "cpp-foreign-functions" && rows[i].ID != "floating-point" {
			continue
		}
		rows[i].Scope += cppNativeScalarScope
		rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_classes.go", "internal/cppbindings/discovery_generate.go")
		rows[i].Evidence = append(rows[i].Evidence, cppNativeScalarEvidence()...)
	}
}
