package main

const cppDynamicBytesScope = " stringToBytes(text) returns independent owning Array<uint8> storage for the complete runtime byte length, while stringFromBytes accepts either fixed or owning uint8 arrays. Explicit stringToBytes<N> retains exact fixed-length conversion. Empty input, all 256 byte values, NUL, invalid UTF-8 and inputs beyond the fixed-array extent limit preserve bytes without Unicode conversion or C-string termination. One range traversal reserves the destination and stages each source once; temporary results and copied mutations retain RAII cleanup. Existing KIR byte-conversion opcodes admit the additional storage shape without a schema or allocator-policy change. Hosted allocation, exact uint8 elements, rejected allocating globals and private concrete C++/C ABI wrappers remain the profile. No zero-copy view, general byte coercion, bounded allocator or native public byte-buffer ABI is added."

func cppDynamicBytesEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/dynamic_bytes_test.go", "TestCPPFrontendDynamicBytes"},
		{"internal/cppfrontendtest/dynamic_bytes_integration_test.go", "TestCPPFrontendDynamicBytesEffects"},
		{"internal/cppfrontendtest/dynamic_bytes_integration_test.go", "TestCPPFrontendDynamicBytesShapes"},
		{"internal/cppfrontendtest/dynamic_bytes_integration_test.go", "TestCPPFrontendDynamicBytesCLI"},
		{"internal/cppfrontendtest/dynamic_bytes_library_test.go", "TestCPPFrontendDynamicBytesLibrary"},
		{"internal/cppfrontendtest/dynamic_bytes_validation_test.go", "TestCPPFrontendDynamicBytesRejections"},
		{"internal/cppfrontendtest/dynamic_bytes_validation_test.go", "TestCPPFrontendDynamicBytesCompilerMemory"},
	}
}
func connectCPPDynamicBytes(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "strings" && rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppDynamicBytesScope
		if source {
			rows[i].Scope += " A 320-input handwritten-Go matrix compares five complete byte arrays, five strings and three metrics per input, including 4095/4096/4097 and 65536-byte payloads through five source modules. Traces, callback/record/Box/class composition, fixed/dynamic round trips, a CLI example, separate scalar clients and normal compiler failure paths provide additional evidence."
			rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/check.cpp", "frontend/cpp/strings.cpp")
		} else {
			rows[i].Implementation = append(rows[i].Implementation, "kir/string_bytes.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/string_bytes_test.go", "TestDynamicStringBytesContract"}, backendEvidence{"kir/string_bytes_test.go", "TestDynamicStringBytesProfiles"})
		}
		rows[i].Evidence = append(rows[i].Evidence, cppDynamicBytesEvidence()...)
	}
}
