package kir

// Loop backedges only admit copyable values. Integer/comparable/ordered constraints
// rule out move-only owners, shared handles, tasks and lifetime-bearing refs;
// unconstrained parameters do not provide that proof. Recurse through storage
// and callable signatures so a container cannot hide an unsafe parameter.
func scalarLoopValueType(function Function, typ Type) bool {
	if typ == "" || typ == TypeVoid {
		return true
	}
	if !validValueType(typ, functionTypeParameters(function)) {
		return false
	}
	if _, parameter := parameterTypeName(typ); parameter {
		constraint := typeParameterConstraint(function, typ)
		return integerParameterConstraint(constraint) || numericParameterConstraint(constraint) || constraint == "comparable" || constraint == "ordered"
	}
	if isOwnershipBearing(typ) || isScalarRef(typ) {
		return false
	}
	if _, value, ok := MapInfo(typ); ok {
		return scalarLoopValueType(function, value)
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return scalarLoopValueType(function, element)
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return scalarLoopValueType(function, element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if !scalarLoopValueType(function, field.Type) {
				return false
			}
		}
	}
	if parameters, result, ok := FunctionInfo(typ); ok {
		if !scalarLoopValueType(function, result) {
			return false
		}
		for _, parameter := range parameters {
			if !scalarLoopValueType(function, parameter) {
				return false
			}
		}
	}
	return true
}
