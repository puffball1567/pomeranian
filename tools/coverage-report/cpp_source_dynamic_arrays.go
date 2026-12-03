package main

func cppDynamicArraySourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/dynamic_arrays_growth_test.go", "TestCPPFrontendDynamicArraysGrowth"},
		{"internal/cppfrontendtest/dynamic_arrays_test.go", "TestCPPFrontendDynamicArraysDifferential"},
		{"internal/cppfrontendtest/dynamic_arrays_test.go", "TestCPPFrontendDynamicArraysNativeMemory"},
		{"internal/cppfrontendtest/dynamic_arrays_validation_test.go", "TestCPPFrontendDynamicArraysRejections"},
		{"internal/cppfrontendtest/dynamic_arrays_validation_test.go", "TestCPPFrontendDynamicArraysCompilerMemory"},
		{"internal/cppfrontendtest/dynamic_arrays_validation_test.go", "TestCPPFrontendDynamicArraysProfiles"},
		{"internal/cppfrontendtest/dynamic_arrays_library_test.go", "TestCPPFrontendDynamicArraysLibrary"},
		{"internal/cppfrontendtest/dynamic_arrays_library_test.go", "TestCPPFrontendDynamicArraysLibraryRejections"},
		{"internal/cppfrontendtest/dynamic_array_spread_test.go", "TestCPPFrontendDynamicArraySpread"},
		{"internal/cppfrontendtest/dynamic_array_spread_test.go", "TestCPPFrontendDynamicArraySpreadRejections"},
	}
}

func connectCPPSourceDynamicArrays(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
		rows[i].Scope = "Hosted independently owned Array<T> values with concrete integer, boolean, float32/float64 or string elements; contextual literals including empty arrays, aliases, value copies, direct parameters/results, synchronous callbacks and private aggregate storage. len, ordered append of 1..64 elements, checked read/write returning {ok,value}, and ordered spread literals such as [...left, item, ...right] (up to 64 concatenation segments) return independent values; invalid signed/unsigned indices produce ordinary failure values, not a bounds trap. Writes, append, and spread concatenation leave source arrays unchanged. Scalar native/C ABI exports can use dynamic arrays internally without publishing vector storage. Handwritten Go equivalents use explicit copies rather than Go slice aliasing."
		rows[i].Remaining = "Shared views/backing storage and slice alias rules, nested-container/owner/reference/callable and nominal/generic aggregate element arrays, raw indexing syntax, general recursive flattening and generic callback signatures, unconstrained/resource-bearing generic loop backedges, capacity/reserve APIs, public dynamic-array/native ABI transport, module constants, bounded/freestanding allocators, recoverable allocation failure and ownership/copy optimization."
		rows[i].Implementation = []string{"frontend/cpp/dynamic_arrays.cpp", "frontend/cpp/dynamic_array_spread.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/strings.cpp"}
		rows[i].Evidence = cppDynamicArraySourceEvidence()
	}
}

func connectCPPBackendDynamicArrays(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Status = syntaxPartial
		rows[i].SourceStatus = syntaxUnsupported // Retained Kinmokusei bridge, not Pomeranian.
		rows[i].Scope = "Concrete hosted dynamic:<scalar|string> KIR values with std::vector RAII storage, independent copies, ordered literal/append evaluation, O(1) length and read-only checked indexing where operand evaluation permits borrowing, and copy-producing checked updates. Signed/unsigned invalid indices return {ok:false,value:default-or-unchanged-copy} without a bounds trap. Recursive signatures require hosted metadata, non-C++ output rejects dynamic KIR, and public ABI validation rejects vector exposure while scalar exports may use it privately. Source/native differential and memory tests exercise this implementation."
		rows[i].Remaining = "Retained Kinmokusei bridge connection, aliasing/views and broader algorithms, resource-bearing/nested-container aggregate elements, public native transport, allocator/resource/failure contracts and copy elimination."
		rows[i].Implementation = []string{"kir/dynamic_array.go", "kir/dynamic_array_validate.go", "kir/dynamic_array_emit.go", "kir/owned.go", "kir/validate.go", "kir/emit_cpp.go", "kir/emit_cpp_expression.go"}
		rows[i].Evidence = append([]backendEvidence{{"kir/dynamic_array_test.go", "TestDynamicArrayValidationAndEmission"}, {"kir/dynamic_array_test.go", "TestDynamicArraySignatureProfiles"}, {"kir/dynamic_array_test.go", "TestDynamicArrayStaging"}, {"kir/dynamic_array_test.go", "TestDynamicArrayConcatValidation"}, {"kir/dynamic_array_move_test.go", "TestDynamicArrayAssignmentMove"}}, cppDynamicArraySourceEvidence()...)
		rows[i].Scope += cppDynamicCollectionScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_collections.go", "kir/ownership_sequence.go", "kir/ownership_effects.go", "kir/conditional_expression.go", "kir/foreign_effects.go", "kir/validate_statements.go")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_collections_test.go", "TestDynamicCollectionValidationAndEmission"}, backendEvidence{"kir/dynamic_collection_ownership_test.go", "TestDynamicCollectionOwnershipSequencing"})
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/conditional_generic_test.go", "TestSelectGenericCollectionCondition"})
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicCollectionEvidence()...)
		rows[i].Scope += cppDynamicIterationScope
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_concat_ownership_test.go", "TestDynamicConcatOwnershipSequencing"})
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicIterationEvidence()...)
		rows[i].Scope += cppGenericLoopScope
		rows[i].Implementation = append(rows[i].Implementation, "kir/generic_loops.go", "kir/value_storage.go")
		rows[i].Evidence = append(rows[i].Evidence, cppGenericLoopEvidence()...)
	}
}
