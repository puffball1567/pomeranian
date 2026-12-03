package kir

// Concrete specializations retain their existing value profile. Symbolic
// arguments must be declared in the caller and carry a recursive copy proof;
// even unused type parameters cannot hide a resource specialization.
func genericFunctionReferenceArgument(function Function, typ Type) bool {
	if validFunctionType(typ, nil) {
		return genericFunctionValueArgument(typ)
	}
	return validFunctionType(typ, functionTypeParameters(function)) && genericCallbackValueType(function, typ)
}
