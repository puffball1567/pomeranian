package main

const cppGenericCollectionScope = " Generic collection callbacks use enclosing constraints for owning-array reduce/reduceRight accumulators and explicit KIR environments. Copyable parameter, fixed-array, owning-array, record and callback accumulator shapes are checked recursively; unknown parameters, move-only owners and lifetime refs do not gain a loop-value proof. Fixed/dynamic comparator results may use signedInteger parameters, and key results may use integer/signedInteger/unsignedInteger parameters; merely comparable, number and floating bounds are insufficient. Existing exact signatures, structural non-null callback proofs, snapshots, proxy materialization and automatic value cleanup remain in effect. Fixed find/sort callback staging preserves null guards without GCC dependent-lambda address warnings. No new opcode, runtime dictionary, closure allocator or manual lifetime mode is added; new generic lists on local arrows and public native templates remain separate work."

func connectCPPGenericCollections(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "arrays", "aggregates", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppGenericCollectionScope
		if source {
			rows[i].Scope += " A 1,280-pair twelve-type matrix checks seven complete owning arrays, twelve copied/fold/find values and eight metrics per type against handwritten Go over lengths 0..4. Eight integer key sorts and four signed comparator sorts compare full fixed/dynamic results with Go stable sort; float copies retain exact bits and owning strings retain all bytes. Thirty-two reached/unreached empty/nonempty rows check traces 12331233/eight calls, 1212/four calls and zero otherwise. Twenty-three compiler inputs cover seven accepted and sixteen normally rejected graphs. Generic source closure capture is not inferred from KIR environment support."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/array_algorithms.cpp", "frontend/cpp/dynamic_algorithms.cpp", "frontend/cpp/generic_function_values.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_generic_collections_test.go", "TestCPPFrontendGenericCollections"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_algorithms.go", "kir/array_algorithms.go", "kir/validate_expression.go", "kir/generic_loops.go", "kir/array_find.go", "kir/array_sort_by.go", "kir/array_sort_compare.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_collection_algorithms_test.go", "TestGenericCollectionAlgorithmConstraints"}, backendEvidence{"kir/generic_collection_algorithms_test.go", "TestGenericCollectionCaptureTransport"})
		}
	}
}
