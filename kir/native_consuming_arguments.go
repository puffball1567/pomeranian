package kir

// Native arguments forward the caller's existing storage to the real C++
// parameter. Language consumption prevents reuse; C++ retains its native
// move/destruction semantics. Ordinary source parameters still own by value.
func cppNativeArgumentParameterType(function Function, index int) (string, bool) {
	p := function.Parameters[index]
	if function.ForeignCPP == nil || function.ForeignCPP.ObjectOperation == "" ||
		p.Ownership != OwnershipConsume || !isNativeObject(p.Type) ||
		index == 0 && nativeMethodOperation(function.ForeignCPP.ObjectOperation) {
		return "", false
	}
	return cppType(p.Type) + "&&", true
}

func cppNativeConsumingArgument(typ Type, mode, argument string) (nativeArgumentEmission, bool) {
	base := cppNativeObjectName(typ)
	rvalue := "std::move(" + argument + ".get())"
	switch mode {
	case "value":
		return nativeArgumentEmission{base, rvalue, base + "&&"}, true
	case "rvalue-ref":
		return nativeArgumentEmission{base + "&&", rvalue, base + "&&"}, true
	case "const-rvalue-ref":
		native := "const " + base + "&&"
		return nativeArgumentEmission{native, "static_cast<" + native + ">(" + rvalue + ")", native}, true
	default:
		return nativeArgumentEmission{}, false
	}
}
