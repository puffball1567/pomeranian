package main

const cppTaskDataScope = " Task arguments/results and closed worker helpers accept recursively copied scalar/fixed-array/structural-record data. Source array construction/indexing/length/updates and record construction/field updates/spreads compose without embedded owners, references, strings, dynamic containers, function values or synchronized handles. Canonical payload traversal retains record declarations, array headers and IEEE guards for unused Task signatures. Independent Go goroutines compare 11 scalar leaf families through array and nested-record jobs, caller/result copy isolation, repeated joins, rebinding, selections and empty defaults. Separate clients, final-state waits and precompleted-state copy allocation probes provide finite evidence; public Task ABI and owner/capture/generic/indirect/nested-task worker boundaries remain restricted."

func connectCPPSourceTaskData(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "tasks-concurrency", "direct-functions", "returns", "aggregates", "local-bindings", "source-module-imports", "c-abi-exports", "floating-point":
		default:
			continue
		}
		rows[i].Scope += cppTaskDataScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tasks.cpp", "frontend/cpp/arrays.cpp", "frontend/cpp/records.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/task_data_test.go", "TestCPPFrontendTaskData"})
	}
}
