package kir

import "strings"

// NativeFreeOperatorSymbol accepts addressable ordinary operator names. The
// namespace prefix uses the ordinary identifier grammar; native type names and
// non-object foreign callables retain their separate, stricter rules.
func NativeFreeOperatorSymbol(symbol string) bool {
	name := symbol
	if at := strings.LastIndex(symbol, "::"); at >= 0 {
		if !validForeignSymbol(symbol[:at]) {
			return false
		}
		name = symbol[at+2:]
	}
	if !NativeOperatorName(name) {
		return false
	}
	if _, ok := NativeScalarConversionType(name); ok {
		return false
	}
	switch name {
	case "operator=", "operator[]", "operator()", "operator bool":
		return false // C++ requires these declarations to be members.
	}
	return true
}

func validNativeFreeSymbol(symbol string) bool {
	return validForeignSymbol(symbol) || NativeFreeOperatorSymbol(symbol)
}
