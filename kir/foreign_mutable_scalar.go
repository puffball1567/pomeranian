package kir

// C++ bool is kept as an exact native type. C boundaries continue to require
// explicit fixed-width integers; neither bool nor a boolean status is silently
// encoded as an integer or assumed compatible with C _Bool.
func foreignMutableScalarType(typ Type, linkage string) bool {
	return isRuntimeInteger(typ) || typ == TypeBool && linkage != "c"
}
