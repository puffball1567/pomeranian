package kir

import "strings"

// DynamicArrayType is an independently owned, variable-length value. It does
// not expose Go-style shared backing storage or references into its elements.
func DynamicArrayType(element Type) Type { return Type("dynamic:" + string(element)) }

func DynamicArrayInfo(t Type) (Type, bool) {
	text, ok := strings.CutPrefix(string(t), "dynamic:")
	e := Type(text)
	_, parameter := parameterTypeName(e)
	return e, ok && (parameter || isOwnedScalar(e) || dynamicArrayValueElement(e, 0))
}

func isDynamicArray(t Type) bool { _, ok := DynamicArrayInfo(t); return ok }

func typeUsesDynamicArrays(t Type) bool {
	if _, value, ok := MapInfo(t); ok {
		return typeUsesDynamicArrays(value)
	}
	if isDynamicArray(t) {
		return true
	}
	if _, e, ok := ArrayInfo(t); ok {
		return typeUsesDynamicArrays(e)
	}
	if fields, ok := RecordInfo(t); ok {
		for _, f := range fields {
			if typeUsesDynamicArrays(f.Type) {
				return true
			}
		}
	}
	if params, result, ok := FunctionInfo(t); ok {
		if typeUsesDynamicArrays(result) {
			return true
		}
		for _, p := range params {
			if typeUsesDynamicArrays(p) {
				return true
			}
		}
	}
	return false
}

func moduleUsesDynamicArrays(m Module) bool {
	found := false
	var body func([]Statement)
	body = func(statements []Statement) {
		for _, s := range statements {
			found = found || typeUsesDynamicArrays(s.Type)
			for _, nested := range statementBodies(s) {
				body(nested)
			}
		}
	}
	for _, f := range m.Functions {
		found = found || typeUsesDynamicArrays(f.Result)
		for _, p := range f.Parameters {
			found = found || typeUsesDynamicArrays(p.Type)
		}
		body(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || typeUsesDynamicArrays(e.Type)
			for _, t := range e.TypeArguments {
				found = found || typeUsesDynamicArrays(t)
			}
		})
	}
	return found
}
