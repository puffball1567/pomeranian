package main

const cppNumericWorkersScope = " Closed task worker graphs support five typed floating math operations, checked float-to-integer conversion, checked integer add/sub/mul, checked div/rem/neg/abs, saturating neg/abs, checked/saturating integer conversion, integer midpoint/GCD/LCM and unsigned bit-ceiling/alignment. Exact scalar success/value and integer overflow/value records can be constructed, copied and passed/returned by nongeneric transitive helpers; Task roots can use copied data or a synchronized Channel argument, and copied data results. A fixed-capacity response protocol compares 430 complete numeric observations per input with independent Go goroutines and exact big integer/rational models. Separate native clients, zero-extra-allocation compute probes and compiler memory checks provide evidence; native calls, owners, references, non-data records and generic/indirect/nested-task worker graphs remain rejected."

func connectCPPSourceNumericWorkers(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operations", "floating-point", "tasks-concurrency", "channels-select", "direct-functions", "returns", "aggregates", "local-bindings", "source-module-imports", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppNumericWorkersScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tasks.cpp", "frontend/cpp/checked_arithmetic.cpp", "frontend/cpp/floating_math.cpp", "frontend/cpp/records.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/numeric_workers_test.go", "TestCPPFrontendNumericWorkers"})
	}
}
