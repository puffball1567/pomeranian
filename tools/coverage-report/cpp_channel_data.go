package main

const cppChannelDataScope = " Channel payloads accept recursive copied scalar/fixed-array/structural-record data, without embedded owners, references, strings, dynamic containers, function values or synchronized handles. Source modules connect bounded FIFO messages to copied-data Task results; sends and receive snapshots isolate later caller/result changes. Unused Channel signatures retain record/array dependencies and IEEE guards. Independent handwritten Go channels compare eleven leaf families, nested metadata, FIFO order, ring wrap, copy isolation and zero defaults. Separate C++ value clients, close interactions and finite no-extra-allocation/partial-construction probes provide evidence; public channel ABI, captures and unrestricted worker graphs remain excluded."

func connectCPPSourceChannelData(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "channels-select", "tasks-concurrency", "direct-functions", "returns", "aggregates", "local-bindings", "source-module-imports", "c-abi-exports", "floating-point":
		default:
			continue
		}
		rows[i].Scope += cppChannelDataScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/channels.cpp", "frontend/cpp/copied_data.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/channel_data_test.go", "TestCPPFrontendChannelData"})
	}
}
