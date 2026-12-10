package kir

// Value-type queries include signatures, otherwise-unused declarations and
// type arguments, so a backend profile cannot be bypassed with dead values.
func typeUses(t Type, predicate func(Type) bool) bool {
	if predicate(t) {
		return true
	}
	if args, specialized := NativeObjectTemplateInfo(t); specialized {
		for _, arg := range args {
			if arg.Kind == "type" && typeUses(arg.Type, predicate) {
				return true
			}
		}
	}
	// A signature or unused null handle must retain its payload's backend
	// profile, including IEEE and fast-math guards for floating storage.
	for _, element := range []func(Type) (Type, bool){ownedScalarElement, boundedBoxElement, scalarRefElement, sharedBoxElement, weakBoxElement, taskElement, channelElement} {
		if payload, ok := element(t); ok {
			return typeUses(payload, predicate)
		}
	}
	if k, v, ok := MapInfo(t); ok {
		return typeUses(k, predicate) || typeUses(v, predicate)
	}
	if element, ok := DynamicArrayInfo(t); ok {
		return typeUses(element, predicate)
	}
	if _, element, ok := arrayDescriptor(t); ok {
		return typeUses(element, predicate)
	}
	if fields, ok := RecordInfo(t); ok {
		for _, field := range fields {
			if typeUses(field.Type, predicate) {
				return true
			}
		}
	}
	if fields, ok := NativeStructFields(t); ok {
		for _, field := range fields {
			if typeUses(field.Type, predicate) {
				return true
			}
		}
	}
	if fields, ok := NativeUnionFields(t); ok {
		for _, field := range fields {
			if typeUses(field.Type, predicate) {
				return true
			}
		}
	}
	if parameters, result, ok := FunctionInfo(t); ok {
		if typeUses(result, predicate) {
			return true
		}
		for _, parameter := range parameters {
			if typeUses(parameter, predicate) {
				return true
			}
		}
	}
	return false
}

func moduleUsesType(m Module, predicate func(Type) bool) bool {
	found := false
	check := func(t Type) { found = found || typeUses(t, predicate) }
	var declarations func([]Statement)
	declarations = func(body []Statement) {
		for _, s := range body {
			check(s.Type)
			for _, nested := range statementBodies(s) {
				declarations(nested)
			}
		}
	}
	for _, f := range m.Functions {
		check(f.Result)
		for _, p := range f.Parameters {
			check(p.Type)
		}
		declarations(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			check(e.Type)
			for _, t := range e.TypeArguments {
				check(t)
			}
		})
	}
	return found
}
