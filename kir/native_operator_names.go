package kir

// NativeOperatorName recognizes complete, canonical native member spellings.
// It accepts no arbitrary expressions, type text or appended specializations.
// Signature, receiver, result and lifetime checks remain independent.
func NativeOperatorName(name string) bool {
	if _, ok := NativeScalarConversionType(name); ok {
		return true
	}
	switch name {
	case "operator+", "operator-", "operator*", "operator/", "operator%",
		"operator&", "operator|", "operator^", "operator~", "operator!",
		"operator==", "operator!=", "operator<", "operator<=", "operator>", "operator>=",
		"operator<<", "operator>>", "operator=", "operator+=", "operator-=", "operator*=",
		"operator/=", "operator%=", "operator&=", "operator|=", "operator^=", "operator<<=", "operator>>=",
		"operator++", "operator--", "operator[]", "operator()", "operator,", "operator&&", "operator||",
		"operator bool":
		return true
	}
	return false
}

func validNativeMethodName(name string) bool {
	return isCIdentifier(name) || NativeOperatorName(name)
}
