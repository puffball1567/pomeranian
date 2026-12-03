package kir

import "fmt"

// DataModelPointerBits returns the pointer width of a supported C++ data model.
func DataModelPointerBits(model string) (int, error) {
	switch model {
	case "":
		return 0, nil
	case "ilp32":
		return 32, nil
	case "lp64", "llp64":
		return 64, nil
	default:
		return 0, fmt.Errorf("unsupported C++ data model %q", model)
	}
}

func cppDataModelContract(model string) string {
	if model == "" {
		return ""
	}
	longBits := 32
	if model == "lp64" {
		longBits = 64
	}
	return fmt.Sprintf("#include <climits>\nstatic_assert(sizeof(int) * CHAR_BIT == 32 && sizeof(long) * CHAR_BIT == %d, \"KIR data-model target mismatch\");\n", longBits)
}

func cppPointerWidthContract(bits uint16) string {
	if bits == 0 {
		return ""
	}
	return fmt.Sprintf("#include <climits>\nstatic_assert(sizeof(void*) * CHAR_BIT == %d, \"KIR pointer-width target mismatch\");\n", bits)
}
