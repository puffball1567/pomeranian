package main

const cppCopyRecordScope = " Generic structural records independently copy owning-array fields and capture-free function values when every symbolic leaf has a numeric/ordered/comparable value bound. Nested records/fixed arrays, dependent defaults, opaque unconstrained forwarding, scoped function references, collection accumulators and copy mutation compose. Copyability does not imply comparability: these records still reject equality and comparable constraints; owning arrays can store these recursively copyable records under an independent element proof. Unknown parameters, resource owners, lexical references, maps and capability-bearing callback slots reject. No new opcode, runtime dictionary, tracing collector, manual lifetime or public native template ABI is introduced."

func connectCPPCopyRecords(rows []backendCapability, source bool) {
	for i := range rows {
		switch rows[i].ID {
		case "portable-generics", "arrays", "aggregates", "closures-function-values":
		default:
			continue
		}
		rows[i].Scope += cppCopyRecordScope
		if source {
			rows[i].Scope += " A 1,280-pair twelve-type matrix compares fourteen full packet arrays, twenty-eight payload/projected values and fourteen callback-presence flags per type with handwritten Go, preserving exact float bits and full string bytes. Sixteen effect rows require trace 1234/four calls when reached and zero otherwise. Twenty-four compiler inputs cover six accepted and eighteen normally rejected graphs."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/generic_copy_values.cpp", "frontend/cpp/generic_records.cpp", "frontend/cpp/generic_callbacks.cpp")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/all_copy_records_test.go", "TestCPPFrontendCopyRecords"})
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/generic_copy_values.go", "kir/generic_records.go", "kir/generic_callbacks.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/generic_copy_values_test.go", "TestGenericCopyRecordsAndTransport"})
		}
	}
}
