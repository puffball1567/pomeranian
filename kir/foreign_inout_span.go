package kir

import "fmt"

// Mutable spans address only the wrapper-local copy. They never grant native
// code mutable access to the caller's array or extend its storage lifetime.
func foreignInOutSpanMode(mode string) bool {
	mode = foreignInOutBaseMode(mode)
	return mode == "inout-span" || mode == "inout-span-fixed"
}

func validateForeignInOutSpan(function Function, value, status Type) error {
	if function.ForeignCPP.LanguageLinkage == "c" {
		return fmt.Errorf("mutable spans require C++ linkage")
	}
	if !foreignArrayValueType(value) {
		return fmt.Errorf("mutable spans require fixed arrays with integer, boolean or string leaves")
	}
	max := uint64(4096)
	if status != TypeVoid {
		max--
	}
	units := uint64(1)
	for typ := value; ; {
		n, element, array := ArrayInfo(typ)
		if !array {
			break
		}
		// Empty array types still validate nested element extents and storage,
		// matching the frontend's type budget rather than hiding oversized leaves.
		if n == 0 {
			n = 1
		}
		if n > max || units > max/n {
			return fmt.Errorf("mutable span array shape exceeds %d storage units", max)
		}
		units *= n
		typ = element
	}
	return nil
}

func cppForeignInOutSpan(function Function) (string, string) {
	n, element, _ := ArrayInfo(function.Parameters[0].Type)
	native := "std::span<" + cppType(element)
	if foreignInOutBaseMode(function.ForeignCPP.ResultPassing) == "inout-span-fixed" {
		native += fmt.Sprintf(", %d", n)
	}
	native += ">"
	// Construct from the owning array, including zero-extent arrays. Only the
	// outer dimension is a span; nested dimensions retain exact array types.
	return native, native + "(kir_inout)"
}

func hasForeignInOutSpan(module Module) bool {
	for _, function := range module.Functions {
		if function.ForeignCPP != nil && foreignInOutSpanMode(function.ForeignCPP.ResultPassing) {
			return true
		}
	}
	return false
}
