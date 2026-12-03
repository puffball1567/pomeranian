package main

const cppChannelScope = "Hosted Channel<T> of recursive scalar/fixed-array/structural-record copied data with explicit 1..65536 element capacities, copied shared communication capabilities, synchronized FIFO blocking send/receive, checked empty handles, idempotent checked close, queued-value draining and automatic state cleanup. Channel arguments compose with checked copied-data-result tasks, transitive workers, source modules and private implementations behind scalar C++/C exports. No per-message allocation; creation/partial-allocation failures are checked. Handwritten Go buffered-channel behavior, multiple producers/consumers, close interactions, argument sequencing and native memory/race checks provide evidence."
const cppChannelRemaining = "Unbuffered rendezvous, select, nonblocking/timed operations, cancellation, direction-only capabilities, arbitrary/reference/owner payloads, channel container/capture/generic/native/public ABI integration, scheduler fairness, bounded waiting, per-project allocator/capacity policy and freestanding/cross-target thread contracts. Empty handles and duplicate-close/send-after-close use checked failure rather than Go blocking/panic behavior. Closing is an explicit communication operation, not manual memory release; dropping a handle does not close the channel or guarantee blocked workers terminate."

func cppChannelSourceEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/channel_data_test.go", "TestCPPFrontendChannelData"},
		{"internal/cppfrontendtest/floating_concurrency_test.go", "TestCPPFrontendFloatingConcurrency"},
		{"internal/cppfrontendtest/channels_test.go", "TestCPPFrontendChannelsDifferential"},
		{"internal/cppfrontendtest/channels_test.go", "TestCPPFrontendChannelsMultipleProducers"},
		{"internal/cppfrontendtest/channels_lifetime_test.go", "TestCPPFrontendChannelsCloseWaiters"},
		{"internal/cppfrontendtest/channels_lifetime_test.go", "TestCPPFrontendChannelsScalarWidths"},
		{"internal/cppfrontendtest/channels_lifetime_test.go", "TestCPPFrontendChannelsCapacityAndCleanup"},
		{"internal/cppfrontendtest/channels_lifetime_test.go", "TestCPPFrontendChannelsAllocationFailure"},
		{"internal/cppfrontendtest/channels_integration_test.go", "TestCPPFrontendChannelsModules"},
		{"internal/cppfrontendtest/channels_integration_test.go", "TestCPPFrontendChannelsLibrary"},
		{"internal/cppfrontendtest/channels_integration_test.go", "TestCPPFrontendChannelsSequencing"},
		{"internal/cppfrontendtest/channels_integration_test.go", "TestCPPFrontendChannelsMultipleConsumers"},
		{"internal/cppfrontendtest/channels_validation_test.go", "TestCPPFrontendChannelsRejections"},
		{"internal/cppfrontendtest/channels_validation_test.go", "TestCPPFrontendChannelsCompilerMemory"},
		{"internal/cppfrontendtest/channels_boundary_test.go", "TestCPPFrontendChannelsWorkerBoundary"},
	}
}
func connectCPPBackendChannels(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "channels-select" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxUnsupported
			rows[i].Scope, rows[i].Remaining = cppChannelScope, "Retained Kinmokusei bridge channel conversion; "+cppChannelRemaining
			rows[i].Implementation = []string{"kir/channels.go", "kir/task_data.go", "kir/channel_runtime.go", "kir/tasks.go", "kir/task_workers.go", "kir/function_value.go", "kir/foreign_effects.go", "kir/validate.go", "kir/emit_cpp.go"}
			rows[i].Evidence = append([]backendEvidence{{"kir/channels_test.go", "TestChannelsValidationAndEmission"}, {"kir/channels_test.go", "TestChannelsRejections"}}, cppChannelSourceEvidence()...)
		}
	}
}
func connectCPPSourceChannels(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID == "channels-select" {
			rows[i].Status, rows[i].SourceStatus = syntaxPartial, syntaxPartial
			rows[i].Scope, rows[i].Remaining = cppChannelScope, cppChannelRemaining
			rows[i].Implementation = []string{"frontend/cpp/copied_data.cpp", "frontend/cpp/channels.cpp", "frontend/cpp/channels.hpp", "frontend/cpp/tasks.cpp", "frontend/cpp/parser.cpp", "frontend/cpp/type_aliases.cpp", "frontend/cpp/check.cpp", "frontend/cpp/lower.cpp", "frontend/cpp/records.cpp", "frontend/cpp/capture_environments.cpp"}
			rows[i].Evidence = cppChannelSourceEvidence()
		}
	}
}
