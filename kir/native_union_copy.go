package kir

func nativeUnionCopy(s Statement) bool {
	return (s.Op == "declare" || s.Op == "assign") && s.Value != nil &&
		s.Value.Op == "variable" && s.Value.Type == s.Type && isNativeUnion(s.Type)
}

func hasNativeUnionCopy(body []Statement) bool {
	for _, statement := range body {
		if nativeUnionCopy(statement) {
			return true
		}
		for _, branch := range statementBodies(statement) {
			if hasNativeUnionCopy(branch) {
				return true
			}
		}
	}
	return false
}

// Lower a proven copy to a scalar read and initialization or assignment.
// Copying only the active member also avoids copying alignment padding.
func lowerNativeUnionCopy(s Statement, member string) Statement {
	read := Expression{Op: "native-union-read", Type: nativeUnionMember(s.Type, member),
		Name: member, Arguments: []Expression{*s.Value}}
	if s.Op == "declare" {
		s.Value = &Expression{Op: "native-union-new", Type: s.Type, Name: member, Arguments: []Expression{read}}
		return s
	}
	if s.Name == s.Value.Name {
		return Statement{Op: "discard", Value: &read}
	}
	to := Expression{Op: "variable", Type: s.Type, Name: s.Name}
	return Statement{Op: "discard", Value: &Expression{Op: "native-union-write", Type: TypeVoid,
		Name: member, Arguments: []Expression{to, read}}}
}
