package kir

// MapType owns its values. Keys may be concrete or integer-constrained parameters; values may carry generic
// leaves whose copy bounds are checked independently in the enclosing function.
// Iteration order and references into storage are not part of this profile.
func MapType(key, value Type) Type { return Type("map:" + string(key) + ":" + string(value)) }

func MapInfo(t Type) (Type, Type, bool) {
	k, v, ok := storageMapShape(t)
	return k, v, ok && dynamicArrayValueElement(v, 0)
}
func isMap(t Type) bool { _, _, ok := MapInfo(t); return ok }

func typeUsesMaps(t Type) bool {
	if isMap(t) {
		return true
	}
	if value, ok := DynamicArrayInfo(t); ok {
		return typeUsesMaps(value)
	}
	if _, e, ok := ArrayInfo(t); ok {
		return typeUsesMaps(e)
	}
	if fields, ok := RecordInfo(t); ok {
		for _, f := range fields {
			if typeUsesMaps(f.Type) {
				return true
			}
		}
	}
	if params, result, ok := FunctionInfo(t); ok {
		if typeUsesMaps(result) {
			return true
		}
		for _, p := range params {
			if typeUsesMaps(p) {
				return true
			}
		}
	}
	return false
}
func moduleUsesMaps(m Module) bool {
	found := false
	var body func([]Statement)
	body = func(statements []Statement) {
		for _, s := range statements {
			found = found || typeUsesMaps(s.Type)
			for _, nested := range statementBodies(s) {
				body(nested)
			}
		}
	}
	for _, f := range m.Functions {
		found = found || typeUsesMaps(f.Result)
		for _, p := range f.Parameters {
			found = found || typeUsesMaps(p.Type)
		}
		body(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || typeUsesMaps(e.Type)
			for _, t := range e.TypeArguments {
				found = found || typeUsesMaps(t)
			}
		})
	}
	return found
}
