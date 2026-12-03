package kir

// Walk typed uses, including locals in nested blocks and expression type
// arguments. Contextual storage checks must not rely on signatures alone.
func walkFunctionTypeUses(function Function, check func(Type) error) error {
	if err := check(function.Result); err != nil {
		return err
	}
	for _, p := range function.Parameters {
		if err := check(p.Type); err != nil {
			return err
		}
	}
	var result error
	var statements func([]Statement)
	statements = func(body []Statement) {
		for _, s := range body {
			if result == nil {
				result = check(s.Type)
			}
			for _, nested := range statementBodies(s) {
				statements(nested)
			}
		}
	}
	statements(function.Body)
	walkStatementExpressions(function.Body, func(e Expression) {
		if result == nil {
			result = check(e.Type)
		}
		for _, typ := range e.TypeArguments {
			if result == nil {
				result = check(typ)
			}
		}
	})
	return result
}
