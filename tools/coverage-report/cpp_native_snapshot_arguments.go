package main

const cppNativeSnapshotArgumentsScope = " Explicit rvalue-ref and const-rvalue-ref input modes preserve exact native T&&/const T&& signatures for all eleven scalars, nominal enums and bounded std::array snapshots, including nested/empty arrays. Constructors, member/static functions and owner-argument free calls borrow or modify only independent wrapper-local values; source arguments remain reusable and native owner consumption stays separate. Scoped/const/reference aliases survive discovery, actual constructor argument categories drive nonthrowing traits, and mutable/volatile references, unsupported leaves and oversized shapes remain rejected. Go/native C++ comparisons include signed widths, exact floating bits with zero/subnormal/infinity/NaN encodings, full array contents after input mutation, overload counters and balanced heap owners. Real optional<array> constructors, public CLI and separate public C++ array/C ABI scalar clients exercise the boundary. No source reference variable, writeback, allocator or refcount is introduced."

func connectCPPSourceNativeSnapshotArguments(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "floating-point", "cpp-foreign-functions", "cpp-foreign-objects", "automatic-ownership", "borrowing-aliases":
		default:
			continue
		}
		rows[i].Scope += cppNativeSnapshotArgumentsScope
		switch rows[i].ID {
		case "arrays", "floating-point", "cpp-foreign-functions", "cpp-foreign-objects":
			rows[i].Implementation = append(rows[i].Implementation, "internal/cppbindings/discovery_snapshot_arguments.go")
		}
		rows[i].Evidence = append(rows[i].Evidence, []backendEvidence{
			{"internal/cppfrontendtest/native_snapshot_arguments_test.go", "TestCPPFrontendNativeSnapshotArguments"},
			{"internal/cppfrontendtest/native_snapshot_arguments_stdlib_test.go", "TestCPPFrontendNativeSnapshotArgumentsStandardLibrary"},
			{"internal/cppfrontendtest/native_snapshot_arguments_integration_test.go", "TestCPPFrontendNativeSnapshotArgumentsCLI"},
			{"internal/cppfrontendtest/native_snapshot_arguments_library_test.go", "TestCPPFrontendNativeSnapshotArgumentsLibrary"},
			{"internal/cppfrontendtest/native_snapshot_arguments_validation_test.go", "TestCPPFrontendNativeSnapshotArgumentsRejections"},
			{"internal/cppfrontendtest/native_snapshot_arguments_validation_test.go", "TestCPPFrontendNativeSnapshotArgumentsDiscoveryGuards"},
		}...)
	}
}
