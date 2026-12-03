package kir

// Owning string arrays use the same bounded dimensions as scalar snapshots.
// Scalar strings keep their explicit ABI modes; views and resource handles do
// not become owning value leaves through an enclosing array.
func nativeStringArrayType(typ Type) bool {
	if !NativeSnapshotType(typ) {
		return false
	}
	for {
		_, element, ok := ArrayInfo(typ)
		if !ok {
			return false
		}
		if element == TypeString {
			return true
		}
		typ = element
	}
}

// Bind once through const storage before copying. A T&& returned by an external
// function can still denote a live owner's fields or shared global storage.
func cppNativeStringArrayCopy(typ Type, call string) string {
	return "  const auto& native_strings = " + call + ";\n  return " + cppType(typ) + "(native_strings);\n"
}
