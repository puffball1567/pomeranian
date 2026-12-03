package kir

import "fmt"

func foreignOutResultMode(mode string) bool {
	return mode == "out-value" || mode == "out-buffer" || foreignOutStatusMode(mode) || foreignOutFieldsMode(mode)
}

// The native call temporarily borrows initialized wrapper-local result storage.
// It must not retain/release the pointer, exceed capacity or perform nonlocal
// exits. These are explicit trusted API obligations, not inferred guarantees.
func validateForeignOutResult(function Function) error {
	f := function.ForeignCPP
	if !f.NoEscape || f.ResultLifetime != "" {
		return fmt.Errorf("output results require noEscape and no borrowed-result lifetime")
	}
	value, status, err := foreignOutTypes(function)
	if err != nil {
		return err
	}
	if foreignOutFieldsMode(f.ResultPassing) {
		return validateForeignOutFields(value, status, f)
	}
	if !foreignOutBufferMode(f.ResultPassing) && foreignMutableScalarType(value, f.LanguageLinkage) {
		return nil
	}
	if foreignOutBufferMode(f.ResultPassing) {
		n, element, array := ArrayInfo(value)
		max := uint64(4096)
		if status != TypeVoid {
			max--
		} // The status field shares the aggregate shape budget.
		if array && n <= max && foreignMutableScalarType(element, f.LanguageLinkage) {
			return nil
		}
	}
	return fmt.Errorf("output results require fixed-width integer or C++ bool values/flat arrays (plain capacity 0..4096, status capacity 0..4095)")
}

// In the canonical list, all explicit inputs precede the synthesized output
// pointer and buffer capacity; nativeArgumentOrder may then permute the list.
// Status modes preserve the exact native return
// type; plain output modes require void and never discard a native status.
func cppForeignOutArguments(function Function) ([]string, []string) {
	value, _, _ := foreignOutTypes(function)
	if foreignOutFieldsMode(function.ForeignCPP.ResultPassing) {
		return cppForeignOutFields(value, function.ForeignCPP)
	}
	if !foreignOutBufferMode(function.ForeignCPP.ResultPassing) {
		return []string{cppType(value) + "*"}, []string{"&kir_output"}
	}
	n, element, _ := ArrayInfo(value)
	pointer := "kir_output.data()"
	if n == 0 {
		pointer = "nullptr"
	}
	return []string{cppType(element) + "*", "std::size_t"}, []string{pointer, "kir_output.size()"}
}

func cppForeignOutResult(function Function, call string) (string, string) {
	value, status, _ := foreignOutTypes(function)
	body := "  " + cppType(value) + " kir_output{};\n"
	if status != TypeVoid {
		return cppType(status), body + "  const auto kir_status = " + call + ";\n  return " + cppType(function.Result) + "{kir_status, kir_output};\n"
	}
	return "void", body + "  " + call + ";\n  return kir_output;\n"
}

func hasForeignOutBuffer(module Module) bool {
	for _, f := range module.Functions {
		if f.ForeignCPP != nil && foreignInOutBaseMode(f.ForeignCPP.ResultPassing) == "inout-buffer" {
			return true
		}
		if f.ForeignCPP != nil && foreignOutBufferMode(f.ForeignCPP.ResultPassing) {
			return true
		}
		if f.ForeignCPP != nil {
			for _, mode := range f.ForeignCPP.OutputPassing {
				if mode == "buffer" {
					return true
				}
			}
		}
	}
	return false
}
