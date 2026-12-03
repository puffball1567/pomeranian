package main

const cppTextValueMethodScope = " Direct byte-string trimAscii/trimAsciiStart/trimAsciiEnd/split/splitN and fixed/owning string-array join methods lower to six checked KIR text operations. ASCII trimming is locale-independent; empty separators split bytes. splitN uses int64 limits: zero yields no parts, negative is unlimited, and positive coalesces the remaining suffix into the last part. join accepts an explicit or empty default separator and preserves empty fields. Forward cursor scanning and in-place result append avoid repeated whole-prefix copies. Receivers and explicit operands run once in source order; borrowed input staging is restricted to proven read-only later operands. Full-byte results agree with handwritten Go and the existing standard text module. Returned strings/arrays have automatic independent storage. Unicode trimming, RegExp splitting, JS coercion, numeric-array join and saved/optional/explicit-type builtin methods remain unsupported."

func connectCPPSourceTextValueMethods(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "arrays", "slices", "methods", "direct-functions", "closures-function-values", "standard-library":
		default:
			continue
		}
		rows[i].Scope += cppTextValueMethodScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/text_processing.cpp", "frontend/cpp/strings.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/call_expressions.hpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/text_value_methods_test.go", "TestCPPFrontendTextValueMethods"})
	}
}
