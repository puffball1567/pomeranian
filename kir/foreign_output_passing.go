package kir

import "fmt"

// Output modes describe wrapper-local storage, never in-place caller mutation.
func foreignOutputPassing(contract *ForeignCPP, index int) string {
	if len(contract.OutputPassing) == 0 {
		return "pointer"
	}
	return contract.OutputPassing[index]
}

func foreignOutputUnits(typ Type, mode, linkage string) (uint64, error) {
	switch mode {
	case "reference":
		if linkage == "c" {
			return 0, fmt.Errorf("reference outputs require C++ linkage")
		}
		// A string is one owning source value, not a writable char buffer or
		// external allocation. Its byte length is not an aggregate shape bound.
		if typ == TypeString {
			return 1, nil
		}
		fallthrough
	case "pointer":
		if !foreignMutableScalarType(typ, linkage) {
			return 0, fmt.Errorf("scalar outputs require fixed-width integers, C++ bool or a C++ string reference")
		}
		return 1, nil
	case "buffer":
		n, element, ok := ArrayInfo(typ)
		if !ok || !foreignMutableScalarType(element, linkage) || n > 4096 {
			return 0, fmt.Errorf("buffer outputs require flat fixed-integer or C++ bool arrays of 0..4096 elements")
		}
		// Match the source aggregate budget, including empty-array storage.
		if n == 0 {
			return 1, nil
		}
		return n, nil
	default:
		return 0, fmt.Errorf("outputPassing must be pointer, reference or buffer")
	}
}
