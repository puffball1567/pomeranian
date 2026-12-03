package main

const cppHexRangesScope = " Hex encoding and decoding reserve independent output and append by range traversal instead of indexing a templated result field. Decoding still validates even length and every digit before allocating, retains lowercase canonical encoding, accepts either input case and publishes no partial bytes on failure. This linear output builder keeps whole-file bounds verification explicit without new unsafe annotations, opcode, schema or allocator policy."

func connectCPPHexRanges(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "strings" {
			continue
		}
		rows[i].Scope += cppHexRangesScope
		if !source {
			rows[i].Implementation = append(rows[i].Implementation, "kir/text_hex.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/text_hex_test.go", "TestTextHexContracts"}, backendEvidence{"kir/text_hex_test.go", "TestTextHexStagingAndPrelude"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/byte_api_hex_test.go", "TestCPPFrontendByteAPIHex"})
	}
}
