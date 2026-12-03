package kir

// Additional free-function projections use the bounded native snapshot profile.
// Legacy const-reference copies keep their existing wider value profile.
func foreignReferenceProjection(mode string) bool {
	p, ok := NativeReferenceResultProjection(mode)
	return ok && !p.Discard
}

func cppForeignProjectedReference(function Function, call string) (string, string) {
	p, _ := NativeReferenceResultProjection(function.ForeignCPP.ResultPassing)
	typ := cppType(function.Result)
	if p.Const {
		typ = "const " + typ
	}
	if p.Rvalue {
		typ += "&&"
	} else {
		typ += "&"
	}
	if function.Result == TypeString {
		// A reference copy must not move from independently live native storage.
		return typ, "  const std::string& native_string = " + call + ";\n  return std::string(native_string);\n"
	}
	if nativeStringArrayType(function.Result) {
		return typ, cppNativeStringArrayCopy(function.Result, call)
	}
	return typ, "  return " + call + ";\n"
}
