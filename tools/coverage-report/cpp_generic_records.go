package main

const cppGenericRecordScope = " Structural record parameters/results recursively containing constrained type parameters support exact-field inference, substitution, fixed/nested record arrays, defaults, source re-exports and concrete contextual callbacks. Record/array equality requires recursive comparability proof. Numeric/ordered/comparable constraints admit copyable value fields; unknown ownership and capability fields in symbolic records reject; owning-array/function fields use an independent recursive copy proof. Private C++ records share field-name template families whose field types are arguments, making generic substitutions identical to concrete types without boundary adapters or runtime type dictionaries. Public concrete record ABI names/fields and automatic ownership remain unchanged."

func connectCPPGenericRecords(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "arrays", "aggregates", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppGenericRecordScope
		rows[i].Scope += " Generated C++ record equality and comparable template parameters share one recursive type predicate. Callable pointers, zero-length arrays of callable pointers, dynamic arrays and maps cannot satisfy the template through their native C++ equality operators."
		if source {
			rows[i].Scope += " A 1,280-pair twelve-type matrix compares sixteen complete values and four equality flags per type with handwritten generic Go, including independent nested copies, exact floating representation and owning string bytes. Sixteen effect rows require trace 12354/five calls when reached and zero calls otherwise. Twenty-two compiler inputs cover four accepted and eighteen normally rejected cases. Generic record declarations/aliases, native public templates and resource-bearing symbolic record signatures remain separate work."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_records.cpp", "frontend/cpp/generic_types.cpp", "frontend/cpp/records.cpp", "frontend/cpp/check.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_generic_records_test.go", "TestCPPFrontendGenericRecords"}, backendEvidence{"internal/cppfrontendtest/record_equality_test.go", "TestCPPFrontendRecordEquality"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/comparable_templates_test.go", "TestCPPFrontendComparableTemplates"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_records.go", "kir/record_emit.go", "kir/value_comparability_cpp.go", "kir/library_records.go", "kir/scalar_types.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_records_test.go", "TestGenericRecordSignaturesAndTransport"}, backendEvidence{"kir/generic_records_test.go", "TestCPPStructuralRecordFamilies"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/callback_storage_test.go", "TestCallbackStorageExecutionAndIdentity"})
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/emit_test.go", "TestPortableComparableConstraintGenerics"})
		}
	}
}
