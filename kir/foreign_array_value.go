package kir

import "strings"

func foreignArrayParameterMode(mode string) bool {
	return mode == "array-value" || mode == "array-const-ref" || mode == "array-const-span" || mode == "array-const-span-fixed"
}

// Explicit array modes permit owning string leaves without widening the
// legacy scalar-array ABI. Records, callbacks and native resources are excluded.
func foreignArrayValueType(typ Type) bool {
	if !strings.HasPrefix(string(typ), "array:") || strings.Count(string(typ), "array:") > 8 {
		return false
	}
	for {
		_, element, ok := ArrayInfo(typ)
		if !ok {
			return false
		}
		if element == TypeString || isRuntimeType(element) {
			return true
		}
		typ = element
	}
}
