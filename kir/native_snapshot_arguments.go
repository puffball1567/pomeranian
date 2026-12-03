package kir

// Snapshot reference categories apply to independent values, never to source
// aliases. Native owner and scalar-string arguments have separate profiles.
func nativeSnapshotArgumentMode(mode string) bool {
	switch mode {
	case "value", "const-ref", "rvalue-ref", "const-rvalue-ref":
		return true
	}
	return false
}

func cppNativeSnapshotArgument(typ Type, mode, arg string) nativeArgumentEmission {
	base := cppType(typ)
	switch mode {
	case "const-ref":
		ref := "const " + base + "&"
		return nativeArgumentEmission{ref, "static_cast<" + ref + ">(" + arg + ")", ref}
	case "rvalue-ref":
		return nativeArgumentEmission{base + "&&", "std::move(" + arg + ")", base + "&&"}
	case "const-rvalue-ref":
		ref := "const " + base + "&&"
		return nativeArgumentEmission{ref, "static_cast<" + ref + ">(std::move(" + arg + "))", ref}
	}
	if nativeStringArrayType(typ) {
		// The wrapper already owns this copy. Transfer it to a by-value callee
		// without another deep copy, using the same category in constructor traits.
		return nativeArgumentEmission{base, "std::move(" + arg + ")", base + "&&"}
	}
	return nativeArgumentEmission{base, arg, base + "&"}
}
