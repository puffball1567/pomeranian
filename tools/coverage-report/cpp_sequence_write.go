package main

func connectCPPSourceSequenceWrite(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "strings", "methods", "portable-generics", "cpp-freestanding":
		default:
			continue
		}
		rows[i].Scope += " Checked with replaces one relative position in a fixed array, owning array or byte string and returns an independent ok/value result. Byte strings also support nonnegative write. Missing positions preserve the original contents and evaluate all operands. Runtime tests compare flags, bytes, array contents and side effects with handwritten C++."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/collection_access.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/sequence_write_test.go", "TestCPPFrontendSequenceWrite"})
		if rows[i].ID == "cpp-freestanding" {
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/sequence_write_test.go", "TestCPPFrontendSequenceWriteFreestanding"})
		}
	}
}
