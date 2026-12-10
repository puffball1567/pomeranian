package kir

import "fmt"

func parameterIndices(f Function) map[string]int {
	indices := make(map[string]int, len(f.Parameters))
	for i, p := range f.Parameters {
		indices[p.Name] = i
	}
	return indices
}

func validateParameterOrders(f Function) error {
	if len(f.ParameterOrders) == 0 {
		return nil
	}
	indices := parameterIndices(f)
	uppers := make(map[string]bool, len(f.ParameterOrders))
	for lower, order := range f.ParameterOrders {
		if lower == order.Upper {
			return fmt.Errorf("KIR function %s: @invariant relation requires two distinct parameters", f.Name)
		}
		for _, name := range []string{lower, order.Upper} {
			index, ok := indices[name]
			if !ok {
				return fmt.Errorf("KIR function %s: @invariant names an unknown parameter: %s", f.Name, name)
			}
			p := f.Parameters[index]
			if !contractInteger(p.Type) || p.Ownership != OwnershipValue {
				return fmt.Errorf("KIR function %s: @invariant relation requires supported by-value fixed-width integer parameters: %s", f.Name, name)
			}
		}
		if f.Parameters[indices[lower]].Type != f.Parameters[indices[order.Upper]].Type {
			return fmt.Errorf("KIR function %s: @invariant relation parameters must have the same integer type", f.Name)
		}
		uppers[order.Upper] = true
	}
	return validateOrderedAssignments(f, f.Body, uppers)
}

func validateOrderedAssignments(f Function, body []Statement, uppers map[string]bool) error {
	for _, statement := range body {
		if statement.Op == "assign" {
			name := statement.Name
			if uppers[name] {
				return fmt.Errorf("KIR function %s: @invariant relation parameter %s must not be reassigned because it bounds another parameter", f.Name, name)
			}
			if _, isLower := f.ParameterOrders[name]; isLower && !statement.MaintainsInvariant {
				return fmt.Errorf("KIR function %s: @invariant relation parameter %s requires @maintains on its assignment", f.Name, name)
			}
		}
		for _, nested := range statementBodies(statement) {
			if err := validateOrderedAssignments(f, nested, uppers); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateOrderedCalls(caller Function, functions map[string]Function) error {
	// Koichiro's relation proof can retain an earlier comparison after a write
	// to its upper operand. Require stable inputs on both sides of each call.
	checked := map[string]bool{}
	var problem error
	walkStatementExpressions(caller.Body, func(e Expression) {
		if problem != nil || e.Op != "call" {
			return
		}
		callee := functions[e.Target]
		if len(callee.ParameterOrders) == 0 {
			return
		}
		indices := parameterIndices(callee)
		for lower, order := range callee.ParameterOrders {
			for _, name := range []string{lower, order.Upper} {
				index := indices[name]
				arg := e.Arguments[index]
				switch arg.Op {
				case "constant":
					problem = validateIntegerConstant(callee.Parameters[index].Type, arg.Value)
				case "variable":
					if !checked[arg.Name] {
						checked[arg.Name] = true
						if statementsAssignName(caller.Body, arg.Name) {
							problem = fmt.Errorf("a relational argument is reassigned: %s", arg.Name)
						}
					}
				default:
					problem = fmt.Errorf("relational arguments require fitting integer literals or unreassigned values")
				}
				if problem != nil {
					problem = fmt.Errorf("KIR function %s: @invariant call to %s: %w", caller.Name, callee.Name, problem)
					return
				}
			}
		}
	})
	return problem
}
