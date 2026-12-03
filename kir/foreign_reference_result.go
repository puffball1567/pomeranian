package kir

// Copying a const reference does not expose native identity or ownership.
// Only recursively supported value types can cross this boundary.
func foreignReferenceCopyType(typ Type) bool {
	return isRuntimeType(typ) || typ == TypeString || foreignArrayValueType(typ)
}

func cppForeignReferenceResult(typ Type, call string) (string, string) {
	return "const " + cppType(typ) + "&", "  return " + call + ";\n"
}
