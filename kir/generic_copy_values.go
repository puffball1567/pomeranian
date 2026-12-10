package kir

// Automatic value copies are separate from equality. Each symbolic leaf needs
// its enclosing bound; container/function fields do not become comparable.
func genericCopyValueType(function Function, typ Type) bool {
	if synchronizedCapability(typ) || isTask(typ) || isSharedHandle(typ) || isOwnedScalar(typ) || isOwnedRecord(typ) || isScalarRef(typ) || isNativeObject(typ) || isBoundedBox(typ) {
		return false
	}
	if _, value, ok := MapInfo(typ); ok {
		return genericCopyValueType(function, value)
	}
	if parameters, result, ok := FunctionInfo(typ); ok {
		for _, p := range parameters {
			if !genericCopyValueType(function, p) {
				return false
			}
		}
		return result == TypeVoid || genericCopyValueType(function, result)
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return genericCopyValueType(function, element)
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return genericCopyValueType(function, element)
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if !genericCopyValueType(function, field.Type) {
				return false
			}
		}
		return true
	}
	return functionComparableValueType(function, typ)
}
