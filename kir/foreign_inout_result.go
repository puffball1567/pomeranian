package kir

import "fmt"

// Native code mutates one wrapper-local snapshot, which becomes the source
// result. The source argument remains an independent value.
func foreignInOutResultMode(mode string) bool {
	mode = foreignInOutBaseMode(mode)
	return mode == "inout-value" || mode == "inout-ref" || foreignInOutBufferMode(mode) || foreignInOutSpanMode(mode)
}

func foreignInOutBufferMode(mode string) bool {
	mode = foreignInOutBaseMode(mode)
	return mode == "inout-buffer" || mode == "inout-buffer-uncounted" || mode == "inout-array-ref"
}

func foreignInOutReferenceMode(mode string) bool {
	mode = foreignInOutBaseMode(mode)
	return mode == "inout-ref" || mode == "inout-array-ref"
}

// Owning strings are admitted only through C++ references to independent
// wrapper-local values, never through the pointer-shaped C boundary.
func foreignInOutOwnedFirstParameter(function Function, index int) bool {
	if index != 0 || len(function.Parameters) == 0 {
		return false
	}
	typ := function.Parameters[0].Type
	if foreignInOutSpanMode(function.ForeignCPP.ResultPassing) {
		return foreignArrayValueType(typ)
	}
	mode := foreignInOutBaseMode(function.ForeignCPP.ResultPassing)
	if mode == "inout-ref" {
		return typ == TypeString
	}
	if mode == "inout-array-ref" {
		_, element, ok := ArrayInfo(typ)
		return ok && element == TypeString
	}
	return false
}

func validateForeignInOutResult(function Function) error {
	f := function.ForeignCPP
	if !f.NoEscape || f.ResultLifetime != "" {
		return fmt.Errorf("inout results require noEscape and no borrowed-result lifetime")
	}
	value, status, err := foreignInOutTypes(function)
	if err != nil {
		return err
	}
	if len(function.Parameters) == 0 || function.Parameters[0].Type != value || function.Parameters[0].Ownership != OwnershipValue {
		return fmt.Errorf("inout result requires a matching value first parameter and result")
	}
	if len(f.ParameterPassing) != 0 && (len(f.ParameterPassing) != len(function.Parameters) || f.ParameterPassing[0] != "value") {
		return fmt.Errorf("inout first parameter must use value passing")
	}
	if foreignInOutReferenceMode(f.ResultPassing) && f.LanguageLinkage == "c" {
		return fmt.Errorf("C linkage does not support mutable references")
	}
	if foreignInOutSpanMode(f.ResultPassing) {
		return validateForeignInOutSpan(function, value, status)
	}
	if !foreignInOutBufferMode(f.ResultPassing) {
		if !foreignMutableScalarType(value, f.LanguageLinkage) && !(foreignInOutBaseMode(f.ResultPassing) == "inout-ref" && value == TypeString) {
			return fmt.Errorf("inout scalar result requires a fixed-width integer, C++ bool or C++ string reference")
		}
		return nil
	}
	n, element, ok := ArrayInfo(value)
	max := uint64(4096)
	if status != TypeVoid {
		max-- // The native status shares the source aggregate storage budget.
	}
	if !ok || n > max || (!foreignMutableScalarType(element, f.LanguageLinkage) && !(foreignInOutBaseMode(f.ResultPassing) == "inout-array-ref" && element == TypeString)) {
		return fmt.Errorf("inout array result requires flat fixed-integer or C++ bool/string elements of 0..%d length", max)
	}
	return nil
}

func cppForeignInOutResult(function Function, call string) (string, string) {
	value, status, _ := foreignInOutTypes(function)
	body := "  " + cppType(value) + " kir_inout = p0;\n"
	if status != TypeVoid {
		return cppType(status), body + "  const auto kir_status = " + call + ";\n  return " + cppType(function.Result) + "{kir_status, kir_inout};\n"
	}
	return "void", body + "  " + call + ";\n  return kir_inout;\n"
}

func cppForeignInOutBufferType(typ Type) string {
	_, element, _ := ArrayInfo(typ)
	return cppType(element) + "*"
}

func cppForeignInOutBufferPointer(typ Type) string {
	n, _, _ := ArrayInfo(typ)
	if n == 0 {
		return "nullptr"
	}
	return "kir_inout.data()"
}
