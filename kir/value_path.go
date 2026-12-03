package kir

// statementIndices centralizes index-bearing operands so new address forms
// cannot disappear from memory, ownership, effect or loop analysis.
func statementIndices(s Statement) []Expression {
	indices := append([]Expression(nil), arrayWriteIndices(s)...)
	for _, step := range s.Path {
		if step.Index != nil {
			indices = append(indices, *step.Index)
		}
	}
	return indices
}

func valueStepType(typ Type, step ValueStep) (Type, bool) {
	if (step.Field == "") == (step.Index == nil) {
		return "", false
	}
	if step.Index != nil {
		_, element, ok := ArrayInfo(typ)
		return element, ok
	}
	_, field, ok := RecordFieldInfo(typ, step.Field)
	return field, ok
}

func valuePathElement(typ Type, path []ValueStep) (Type, bool) {
	if len(path) == 0 {
		return "", false
	}
	for _, step := range path {
		var ok bool
		typ, ok = valueStepType(typ, step)
		if !ok {
			return "", false
		}
	}
	return typ, true
}

// valueReadPath does not copy intermediate arrays/records or duplicate selector
// calls. It is used only after expression validation has established arities.
func valueReadPath(e Expression) (Expression, []ValueStep, bool) {
	var reverse []ValueStep
	var array, record bool
	for e.Op == "array-index" || e.Op == "record-field" {
		if e.Op == "record-field" {
			reverse = append(reverse, ValueStep{Field: e.Name})
			record = true
		} else {
			index := e.Arguments[1]
			reverse = append(reverse, ValueStep{Index: &index})
			array = true
		}
		e = e.Arguments[0]
	}
	path := make([]ValueStep, len(reverse))
	for i := range reverse {
		path[len(reverse)-1-i] = reverse[i]
	}
	return e, path, array && record
}
