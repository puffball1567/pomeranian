package kir

// A native rvalue owns its result independently of the caller's bindings.
// Staging materializes it once and retains it through the enclosing call.
// Ordinary type/call validation and ownership flow remain authoritative.
func nativeOwnerArgument(e Expression) bool {
	return isNativeObject(e.Type) && (e.Op == "variable" || nativeOwnerRValue(e))
}

func nativeOwnerRValue(e Expression) bool {
	return isNativeObject(e.Type) && ownerCallRValue(e)
}
