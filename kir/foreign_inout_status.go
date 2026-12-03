package kir

// Normalize only explicitly supported adapters. Unknown suffixes remain unknown
// so a misspelled contract cannot silently discard a native return value.
func foreignInOutBaseMode(mode string) string {
	switch mode {
	case "inout-value-status":
		return "inout-value"
	case "inout-buffer-status":
		return "inout-buffer"
	case "inout-buffer-uncounted-status":
		return "inout-buffer-uncounted"
	case "inout-ref-status":
		return "inout-ref"
	case "inout-array-ref-status":
		return "inout-array-ref"
	case "inout-span-status":
		return "inout-span"
	case "inout-span-fixed-status":
		return "inout-span-fixed"
	}
	return mode
}

func foreignInOutTypes(function Function) (value, status Type, err error) {
	mode := function.ForeignCPP.ResultPassing
	if foreignInOutBaseMode(mode) == mode {
		return function.Result, TypeVoid, nil
	}
	return foreignStatusResultTypes(function.Result, function.ForeignCPP.LanguageLinkage)
}
