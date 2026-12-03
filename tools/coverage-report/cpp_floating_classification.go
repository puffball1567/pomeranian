package main

func floatingClassificationSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/floating_classification_test.go", "TestCPPFrontendFloatingClassificationDifferential"},
		{"internal/cppfrontendtest/floating_classification_test.go", "TestCPPFrontendFloatingClassificationCompilerMemory"},
		{"internal/cppfrontendtest/floating_classification_integration_test.go", "TestCPPFrontendFloatingClassificationModules"},
		{"internal/cppfrontendtest/floating_classification_integration_test.go", "TestCPPFrontendFloatingClassificationLibrary"},
		{"internal/cppfrontendtest/floating_classification_validation_test.go", "TestCPPFrontendFloatingClassificationBindingAndRejections"},
	}
}

func connectCPPSourceFloatingClassification(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "floating-point" && rows[i].ID != "numeric-operations" {
			continue
		}
		rows[i].Scope += " Typed isFinite/isNaN/isInfinite/signBit predicates accept float32/float64, including signed zeros, subnormals, infinities and signed NaNs; their operands run once and no JavaScript coercion or boxed number is introduced."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/floating_classification.cpp")
		rows[i].Evidence = append(rows[i].Evidence, floatingClassificationSourceEvidence()...)
	}
}
