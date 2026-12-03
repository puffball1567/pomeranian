package main

func connectCPPSourceOwnedArrayMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "slices", "automatic-ownership", "borrowing-aliases", "aggregates", "named-types", "source-module-imports", "standard-library":
		default:
			continue
		}
		rows[i].Scope += " Owner arrays expose write/replace/push/insert/pop/shift/removeAt/reserve/capacity/swap/move/clear/truncate methods with byte-identical KIR to existing arrayBox builtins. Capacity is read-only, other receivers are mutably borrowed, and incoming Boxes are consumed even on a failed insertion/replacement. Existing declared extensions retain precedence and ordinary value-array extraction retains its independent {ok,value,rest} contract. Core receiver/operands stage once in source order: finished factory borrows may end per stage, held inputs cannot be changed during preparation, transferred values cannot be read later, and live receiver views prevent mutation. Push/insert propagate destination context into Box literals, including narrow integers and binary32, while rejecting out-of-range literals. Methods add no runtime adapter or implicit payload copies."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/owned_array_methods.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp")
		for _, name := range []string{"TestCPPFrontendOwnedArrayMethods", "TestCPPFrontendOwnedArrayMethodsCanonicalIR"} {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_array_methods_test.go", name})
		}
		for _, name := range []string{"TestCPPFrontendOwnedArrayMethodsShapes", "TestCPPFrontendOwnedArrayMethodsRejections", "TestCPPFrontendOwnedArrayMethodsCompilerMemory"} {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_array_methods_validation_test.go", name})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/owned_array_methods_allocations_test.go", "TestCPPFrontendOwnedArrayMethodsAllocations"})
	}
}
