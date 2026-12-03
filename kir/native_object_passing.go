package kir

import "fmt"

// Source value arguments always enter independent by-value wrapper snapshots.
// A const-ref mode borrows only that snapshot during the trusted native call.
func nativeObjectParameterMode(f Function, index int) string {
	if len(f.ForeignCPP.ParameterPassing) == 0 {
		return "value"
	}
	return f.ForeignCPP.ParameterPassing[index]
}

func validateNativeObjectPassing(f Function) error {
	modes := f.ForeignCPP.ParameterPassing
	if len(modes) == 0 {
		for i, p := range f.Parameters {
			if p.Type == TypeString {
				return fmt.Errorf("native strings require explicit passing modes")
			}
			if isNativeObject(p.Type) && !(i == 0 && nativeMethodOperation(f.ForeignCPP.ObjectOperation)) {
				return fmt.Errorf("native owner arguments require explicit passing modes")
			}
		}
		return nil
	}
	if len(modes) != len(f.Parameters) {
		return fmt.Errorf("native object passing modes must match all wrapper parameters")
	}
	method := nativeMethodOperation(f.ForeignCPP.ObjectOperation)
	for i, mode := range modes {
		if method && i == 0 {
			if mode != "receiver" {
				return fmt.Errorf("native method first passing mode must identify its receiver")
			}
			continue
		}
		if isNativeObject(f.Parameters[i].Type) {
			if _, ok := NativeObjectArgumentOwnership(mode); !ok {
				return fmt.Errorf("unsupported native owner argument passing mode %q", mode)
			}
			continue
		}
		if f.Parameters[i].Type == TypeString {
			if _, ok := cppNativeStringArgument(mode, "value"); !ok {
				return fmt.Errorf("unsupported native string passing mode %q", mode)
			}
			continue
		}
		if !nativeSnapshotArgumentMode(mode) {
			return fmt.Errorf("unsupported native snapshot passing mode %q", mode)
		}
	}
	return nil
}
