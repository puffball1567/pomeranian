package main

const cppBoundedSnapshotScope = " Ordered mixed calls can pass checked bool/{ok,value} observations of temporary BoundedBox constructors, copy-value factories and selections alongside stable Box/record/native/bounded owners or borrowed Box fields. Value snapshots release temporary slots before later operands and before the callee; existing variables remain borrowed and selected existing owners retain inferred transfers. Independent Go models cover nine payload families at capacities zero/one/two, complete event/value strings, callee slot reuse, zero surviving slots/resources and separate C++/scalar C ABI clients. Allocation counters detect no extra heap work for snapshot staging. Symbolic/resource generic factory arguments, reference/channel factory parameters, unproved shared/task temporaries and unsafe alias/partial-transfer flows remain excluded. No manual release, refcount or new lifetime wrapper is introduced."

func connectCPPSourceBoundedSnapshots(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "automatic-ownership", "borrowing-aliases", "direct-functions", "returns", "local-bindings", "aggregates", "cpp-foreign-objects", "cpp-bounded-memory", "closures-function-values", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppBoundedSnapshotScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/bounded_boxes.cpp", "frontend/cpp/owned_values.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/bounded_snapshots_test.go", "TestCPPFrontendBoundedSnapshots"})
	}
}
