package kir

// Managed scalar storage carries a complete concrete value. Floating values
// use their ordinary type and width; storage never canonicalizes their bits.
// Complex and aggregate payloads retain their separate storage restrictions.
func managedScalarPayload(t Type) bool {
	return t == TypeBool || isRuntimeInteger(t) || isFloating(t)
}
