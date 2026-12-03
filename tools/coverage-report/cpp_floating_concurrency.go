package main

const cppFloatingConcurrencyScope = " Task and synchronized Channel accept float32/float64 with matching-width copied arguments, scalar results and FIFO payloads. Closed transitive workers support scalar arithmetic/conversion, integer/float bit casts, floating classification and sign/neighbor operations; foreign/native calls, owners, generic/indirect workers and nested task starts remain rejected. Signature-only floating handles retain IEEE guards. Independent handwritten Go goroutines and typed channels compare raw bits, arithmetic, repeated task joins, alias/rebinding isolation and close/drain behavior. Separate clients, final-task automatic-wait probes and allocation-free message-loop observations provide finite evidence."

func connectCPPSourceFloatingConcurrency(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "tasks-concurrency", "channels-select", "floating-point", "direct-functions", "returns", "local-bindings", "source-module-imports", "c-abi-exports":
		default:
			continue
		}
		rows[i].Scope += cppFloatingConcurrencyScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/tasks.cpp", "frontend/cpp/channels.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/floating_concurrency_test.go", "TestCPPFrontendFloatingConcurrency"})
	}
}
