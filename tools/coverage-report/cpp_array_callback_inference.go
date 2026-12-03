package main

func connectCPPSourceArrayCallbackInference(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "arrays", "slices", "closures-function-values", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += " Fixed and owning array algorithms specialize named generic callbacks from checked input elements, optional int64 indices, comparator operands and reduction seeds. Explicit prefixes stay fixed; remaining parameters infer before fallback defaults, without guessing callback results. Source reexports and capture-free module arrows use ordinary constraint/copy checks. A handwritten Go model compares 1,024 inputs across twelve families, including complete dynamic/fixed arrays, reductions, predicates, sorting and flatMap. Native effects, owning composition, concrete scalar library clients, CLI and normal compiler failures retain memory gates; this introduces no runtime polymorphic value or new KIR operation."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_callback_inference.cpp", "frontend/cpp/array_callback_inference.hpp", "frontend/cpp/check.cpp", "frontend/cpp/type_parameter_defaults.cpp", "frontend/cpp/generic_function_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence,
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_test.go", "TestCPPFrontendArrayCallbackInferenceTransport"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_test.go", "TestCPPFrontendArrayCallbackInference"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_integration_test.go", "TestCPPFrontendArrayCallbackInferenceShapes"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_integration_test.go", "TestCPPFrontendArrayCallbackInferenceEffects"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_integration_test.go", "TestCPPFrontendArrayCallbackInferenceCLI"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_library_test.go", "TestCPPFrontendArrayCallbackInferenceLibrary"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_validation_test.go", "TestCPPFrontendArrayCallbackInferenceRejections"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_validation_test.go", "TestCPPFrontendArrayCallbackInferenceLegacy"},
			backendEvidence{"internal/cppfrontendtest/array_callback_inference_validation_test.go", "TestCPPFrontendArrayCallbackInferenceCompilerMemory"})
		switch rows[i].ID {
		case "arrays", "slices", "closures-function-values":
			rows[i].Scope += " Inline array arrows receive result context from a typed map result, a fold accumulator, a void visitor or a Box transform payload. Fixed, owning and Box inputs retain their existing shapes and traversal order."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/arrow_arguments.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/array_arrow_result_test.go", "TestCPPFrontendArrayArrowResultContext"})
			rows[i].Scope += " A typed flatMap destination supplies fixed chunk geometry or a literal element type for inline arrows, including zero-length chunks, fixed literal branches and variable-length conditional chunks on owning/Box inputs."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_flat.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_arrow_context_test.go", "TestCPPFrontendFlatMapArrowContext"})
			rows[i].Scope += " On owning and Box inputs, inline flatMap blocks with a typed owning destination select a common owning chunk when literal returns have different lengths. Equal-length and empty literal returns retain their fixed chunk types."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_block_context_test.go", "TestCPPFrontendFlatMapBlockContext"})
			rows[i].Scope += " Inferred flatMap blocks also combine checked existing chunks, calls, literals and spreads of the destination element type. A common fixed shape stays fixed. Owning joins convert only the selected fixed return."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_join_context_test.go", "TestCPPFrontendFlatMapJoinContext"})
			rows[i].Scope += " Inline flatMap return conditionals support mixed fixed and owning branches, nested conditions and contextual empty literals. Equal fixed shapes retain fixed chunks, and only the selected branch executes."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_select_context_test.go", "TestCPPFrontendFlatMapSelectContext"})
			rows[i].Scope += " Copyable fixed inputs with an owning destination support inferred fixed and owning chunks. The C++ loop appends each chunk directly, including results beyond the fixed extent limit."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_algorithms.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/fixed_flat_map_owning_context_test.go", "TestCPPFrontendFixedFlatMapOwningContext"})
			rows[i].Scope += " Resolved non-null named, generic and borrowed method callbacks can stream chunks from fixed inputs into owning results. A fixed chunk extent permits one exact output reservation."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/fixed_flat_map_callbacks_test.go", "TestCPPFrontendFixedFlatMapCallbacks"})
			rows[i].Scope += " Owning flatMap results reuse the first nonempty owning chunk's storage and move later elements, including on Box payloads."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_chunk_storage_test.go", "TestCPPFrontendFlatMapChunkStorage"})
			rows[i].Scope += " Inferred flatMap spread and concat segments use the owning destination element type before any typed operand. Fixed chunks keep their shape when it fits, and oversized joins become owning chunks under the typed destination."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_spread_context_test.go", "TestCPPFrontendFlatMapSpreadContext"})
			rows[i].Scope += " The flatMap element context reaches nested builtin concat calls and method chains, including fixed/owning conditional operands while preserving declared method lookup."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_nested_concat_test.go", "TestCPPFrontendFlatMapNestedConcat"})
			rows[i].Scope += " Plain returned literals use owning chunks when the typed destination would otherwise exceed the fixed storage or rank limits, including conditional returns and Box projections."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_literal_budget_test.go", "TestCPPFrontendFlatMapLiteralBudget"})
			rows[i].Scope += " Without a destination annotation, checked flatMap chunks with matching element types join across differing shapes. Empty literals take their type from another checked array branch or return."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_inferred_chunks_test.go", "TestCPPFrontendFlatMapInferredChunks"})
			rows[i].Scope += " In unannotated flatMap callbacks, plain number-only chunks can take a consistent numeric width from checked siblings across conditional branches and block returns."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_numeric_inference_test.go", "TestCPPFrontendFlatMapNumericInference"})
			rows[i].Scope += " Computed elements in plain mixed chunks can supply the same numeric evidence in their lexical scope, including calls, captured values, indexed values and locals."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_mixed_literals_test.go", "TestCPPFrontendFlatMapMixedLiterals"})
			rows[i].Scope += " Typed fixed or owning spreads supply numeric evidence for literal segments without a destination annotation. Fixed chunks with numeric literals retain their shape within the storage budget; larger joins use owning chunks."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_inferred_spreads_test.go", "TestCPPFrontendFlatMapInferredSpreads"})
			rows[i].Scope += " Numeric evidence reaches inline literals nested inside spreads, including typed sibling returns, nested owning sources, fixed results and empty pieces with a known width."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_nested_spreads_test.go", "TestCPPFrontendFlatMapNestedSpreads"})
			rows[i].Scope += " Unannotated flatMap callbacks infer numeric literals in builtin concat calls across operands and returns, including empty operands, conditional chunks, spread sources and owning fallback past the fixed limit."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_inferred_concat_test.go", "TestCPPFrontendFlatMapInferredConcat"})
			rows[i].Scope += " Builtin array concat methods also infer literal receivers, including chains with builtin free calls, spreads and fixed-storage fallback. Declared receiver types and string methods retain their dispatch."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_member_concat_test.go", "TestCPPFrontendFlatMapMemberConcat"})
			rows[i].Scope += " Conditional receivers of builtin array concat methods use evidence from either branch and the arguments, including empty, fixed and owning branches. Conditional record receivers retain callable-field dispatch."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_conditional_concat_test.go", "TestCPPFrontendFlatMapConditionalConcat"})
			rows[i].Scope += " Entirely empty concatenations can acquire their element type from later chain operands, spread siblings or other returns, including inferred integer, string and boolean chunks."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_empty_concat_test.go", "TestCPPFrontendFlatMapEmptyConcat"})
			rows[i].Scope += " Empty conditional and block returns can retain the fixed zero length established by a checked [0]T chunk. Zero-length producers still execute when selected."
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/flat_map_zero_shape_test.go", "TestCPPFrontendFlatMapZeroShape"})
		}
	}
}
