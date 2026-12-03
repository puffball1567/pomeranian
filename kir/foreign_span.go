package kir

import "strconv"

// A span is a call-scoped view of the wrapper's owned snapshot. It never
// grants native code mutable access or extends the argument lifetime.
func cppForeignConstSpan(typ Type, argument string) (string, string) {
	_, element, _ := ArrayInfo(typ)
	native := "std::span<const " + cppType(element) + ">"
	return native, native + "(" + argument + ".data(), " + argument + ".size())"
}

func cppForeignFixedConstSpan(typ Type, argument string) (string, string) {
	length, element, _ := ArrayInfo(typ)
	native := "std::span<const " + cppType(element) + ", " + strconv.FormatUint(length, 10) + ">"
	// The std::array constructor checks extent and handles zero-length arrays.
	return native, native + "(" + argument + ")"
}
func hasForeignPassingMode(module Module, wanted string) bool {
	for _, function := range module.Functions {
		if function.ForeignCPP == nil {
			continue
		}
		for _, mode := range function.ForeignCPP.ParameterPassing {
			if mode == wanted {
				return true
			}
		}
	}
	return false
}
