package main

const cppTextTransformScope = " Six direct byte-string methods (toLowerAscii/toUpperAscii/stripPrefix/stripSuffix/cut/cutLast) lower to independently validated KIR transforms. Case conversion changes ASCII letters only and preserves all other bytes without locale dependence. Prefix/suffix removal strips at most one exact match. First/last literal cuts return owning {found,before,after} records, preserve the original in before on a miss and define empty separators at the start/end respectively. Receiver and operand evaluation order, independent results, record storage and callback chains retain existing checks. Exhaustive byte cases and complete native results are compared with handwritten Go and the standard text module. Unicode case folding, regex matching, JS coercion and saved/optional/explicit-type builtin calls remain unsupported."

func connectCPPSourceTextTransforms(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "strings", "methods", "direct-functions", "aggregates", "standard-library", "closures-function-values", "arrays":
		default:
			continue
		}
		rows[i].Scope += cppTextTransformScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/text_transforms.cpp", "frontend/cpp/strings.cpp", "frontend/cpp/collection_methods.cpp", "frontend/cpp/call_expressions.hpp", "frontend/cpp/records.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/text_transforms_test.go", "TestCPPFrontendTextTransforms"})
	}
}
