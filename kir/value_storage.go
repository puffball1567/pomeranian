package kir

// containsFunctionStorage follows value fields/elements, not a callable's
// signature. Function-bearing values remain noncomparable even when all
// stored callbacks are nil, including in a zero-length array.
func containsFunctionStorage(typ Type) bool {
	if isFunctionValue(typ) {
		return true
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return containsFunctionStorage(element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if containsFunctionStorage(field.Type) {
				return true
			}
		}
	}
	return false
}

// Concrete value equality must be valid on both targets. C++ pointer equality
// must not accidentally make a function-bearing record/array comparable in Go.
func comparableValueType(typ Type) bool {
	return (isNativeEnum(typ) || isRuntimeType(typ) || isComplex(typ) || isArray(typ) || isRecord(typ)) && !isMoveOnly(typ) && !containsFunctionStorage(typ) && !typeUsesDynamicArrays(typ) && !typeUsesMaps(typ)
}

// genericComparableType is the KIR comparable subset whose equality semantics
// are defined for both backends. String/floating-point values are supported
// by C++; modules containing them remain unavailable to the current Go emitter.
func genericComparableType(typ Type) bool {
	if isNativeEnum(typ) || typ == TypeString || typ == TypeBool || isRuntimeInteger(typ) || isFloating(typ) || isComplex(typ) {
		return true
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return genericComparableType(element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if !genericComparableType(field.Type) {
				return false
			}
		}
		return true
	}
	return false
}
