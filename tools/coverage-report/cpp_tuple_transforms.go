package main

func connectCPPTupleTransforms(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "multiple-results", "aggregates", "slices", "methods", "portable-generics", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Copyable positional tuples support slice, concat, toReversed and withElement with precise heterogeneous result types. Slice bounds and replacement positions are checked constants, including module integer constants; negative positions are relative, slice bounds clamp, and invalid replacements are rejected. Concat combines tuples/fixed arrays within 64 positions and reuses tuple-concat. Sources and replacements are evaluated once in order, with independent owning value copies and declared extension precedence. Dynamic tuple-transform bounds, dynamic-array concat segments and capability/unproved generic copies remain rejected."
		if source {
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tuple_transforms.cpp", "frontend/cpp/tuple_transforms.hpp", "frontend/cpp/tuple_transform_bounds.cpp", "frontend/cpp/tuple_transform_bounds.hpp", "frontend/cpp/tuple_sequences.cpp", "frontend/cpp/check.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/tuple_transforms.go", "kir/tuple_concat.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/tuple_transforms_test.go", "TestTupleTransformContracts"})
		}
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/tuple_transforms_test.go", "TestCPPFrontendTupleTransforms"},
			backendEvidence{"internal/cppfrontendtest/tuple_transforms_test.go", "TestCPPFrontendTupleTransformsEffects"},
			backendEvidence{"internal/cppfrontendtest/tuple_transforms_test.go", "TestCPPFrontendTupleTransformsFreestanding"},
			backendEvidence{"internal/cppfrontendtest/tuple_transforms_validation_test.go", "TestCPPFrontendTupleTransformsShapes"},
			backendEvidence{"internal/cppfrontendtest/tuple_transforms_validation_test.go", "TestCPPFrontendTupleTransformsRejections"},
			backendEvidence{"internal/cppfrontendtest/tuple_transforms_validation_test.go", "TestCPPFrontendTupleTransformsCompilerMemory"})
	}
}
