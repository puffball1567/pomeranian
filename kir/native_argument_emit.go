package kir

import "fmt"

type nativeArgumentEmission struct{ signature, expression, actual string }

func cppNativeObjectArgument(function Function, index int) nativeArgumentEmission {
	p := function.Parameters[index]
	mode := nativeObjectParameterMode(function, index)
	arg := fmt.Sprintf("p%d", index)
	if isNativeObject(p.Type) {
		if plan, consuming := cppNativeConsumingArgument(p.Type, mode, arg); consuming {
			return plan
		}
		typ := cppNativeObjectName(p.Type) + "&"
		if mode == "const-ref" {
			typ = "const " + typ
		}
		return nativeArgumentEmission{typ, arg + ".get()", typ}
	}
	if p.Type == TypeString {
		if plan, ok := cppNativeStringArgument(mode, arg); ok {
			return plan
		}
	}
	return cppNativeSnapshotArgument(p.Type, mode, arg)
}
