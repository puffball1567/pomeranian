package kir

import "fmt"

func foreignOutStatusMode(mode string) bool {
	return mode == "out-value-status" || mode == "out-buffer-status" || mode == "out-fields-status"
}

func foreignOutBufferMode(mode string) bool {
	return mode == "out-buffer" || mode == "out-buffer-status"
}

// The record is a source wrapper value, not a native struct ABI. Neither a
// status code nor partially written output is interpreted as success/failure.
func foreignOutTypes(function Function) (value, status Type, err error) {
	if !foreignOutStatusMode(function.ForeignCPP.ResultPassing) {
		return function.Result, TypeVoid, nil
	}
	return foreignStatusResultTypes(function.Result, function.ForeignCPP.LanguageLinkage)
}

func foreignStatusResultTypes(result Type, linkage string) (value, status Type, err error) {
	fields, ok := RecordInfo(result)
	if !ok || len(fields) != 2 || fields[0].Name != "status" || fields[1].Name != "value" || !foreignMutableScalarType(fields[0].Type, linkage) {
		return "", "", fmt.Errorf("status output requires exactly {status: fixed-width integer or C++ bool, value: output type}")
	}
	return fields[1].Type, fields[0].Type, nil
}
