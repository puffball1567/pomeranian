package kir

func foreignSnapshotRvalueMode(mode string) bool {
	return mode == "rvalue-ref" || mode == "const-rvalue-ref"
}

func hasForeignRvalueArguments(module Module) bool {
	for _, f := range module.Functions {
		if f.ForeignCPP == nil {
			continue
		}
		for _, mode := range f.ForeignCPP.ParameterPassing {
			if foreignSnapshotRvalueMode(mode) || mode == "string-rvalue-ref" || mode == "string-const-rvalue-ref" {
				return true
			}
		}
	}
	return false
}

// Reuse the native value-category emitters without widening pointer, buffer or
// inout profiles. The source arguments remain independent owning values.
func cppForeignRvalueArgument(typ Type, mode, arg string) (string, string, bool) {
	if foreignSnapshotRvalueMode(mode) && NativeSnapshotType(typ) {
		p := cppNativeSnapshotArgument(typ, mode, arg)
		return p.signature, p.expression, true
	}
	if typ == TypeString {
		switch mode {
		case "string-rvalue-ref", "string-const-rvalue-ref", "string-view-const-ref", "string-view-rvalue-ref", "string-view-const-rvalue-ref":
			p, ok := cppNativeStringArgument(mode, arg)
			return p.signature, p.expression, ok
		}
	}
	return "", "", false
}
