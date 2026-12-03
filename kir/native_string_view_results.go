package kir

// View references are materialized as owning byte strings, not string
// references. Their native category must remain explicit in the contract.
func NativeStringViewResultProjection(mode string) (NativeReferenceProjection, bool) {
	switch mode {
	case "string-view-ref-copy":
		return NativeReferenceProjection{}, true
	case "string-view-const-ref-copy":
		return NativeReferenceProjection{Const: true}, true
	case "string-view-rvalue-ref-copy":
		return NativeReferenceProjection{Rvalue: true}, true
	case "string-view-const-rvalue-ref-copy":
		return NativeReferenceProjection{Const: true, Rvalue: true}, true
	}
	return NativeReferenceProjection{}, false
}

func NativeStringViewResultMode(mode string) bool {
	_, ref := NativeStringViewResultProjection(mode)
	return mode == "string-view-copy" || ref
}

func cppNativeStringViewResult(mode, call string) (string, string) {
	typ := "std::string_view"
	if p, ok := NativeStringViewResultProjection(mode); ok {
		if p.Const {
			typ = "const " + typ
		}
		if p.Rvalue {
			typ += "&&"
		} else {
			typ += "&"
		}
	}
	// Copy the descriptor before an input view temporary dies at the end of
	// this full expression, then copy bytes while its owning snapshot is live.
	return typ, "  const auto kir_view = " + call + ";\n" +
		"  if (kir_view.empty()) return std::string{};\n" +
		"  return std::string(kir_view.data(), kir_view.size());\n"
}
