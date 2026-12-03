package kir

// A callable signature needs string declarations and the hosted policy even
// when the callback is null or the containing function is never invoked.
func typeUsesStrings(typ Type) bool {
	if payload, ok := ownedScalarElement(typ); ok {
		return typeUsesStrings(payload)
	}
	if payload, ok := scalarRefElement(typ); ok {
		return typeUsesStrings(payload)
	}
	if k, v, ok := MapInfo(typ); ok {
		return typeUsesStrings(k) || typeUsesStrings(v)
	}
	if typ == TypeString {
		return true
	}
	if element, ok := DynamicArrayInfo(typ); ok {
		return typeUsesStrings(element)
	}
	if _, element, ok := ArrayInfo(typ); ok {
		return typeUsesStrings(element)
	}
	if parameters, result, ok := FunctionInfo(typ); ok {
		if typeUsesStrings(result) {
			return true
		}
		for _, parameter := range parameters {
			if typeUsesStrings(parameter) {
				return true
			}
		}
	}
	if fields, ok := RecordInfo(typ); ok {
		for _, field := range fields {
			if typeUsesStrings(field.Type) {
				return true
			}
		}
	}
	return false
}
