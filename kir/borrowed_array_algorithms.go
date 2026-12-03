package kir

import (
	"fmt"
	"strings"
)

// A target is called synchronously with a private environment prefix. There
// is no owner-bearing function value to store, return or pass to foreign code.
func borrowedArrayAlgorithm(op string) bool {
	normal, ok := strings.CutPrefix(op, "borrowed-")
	return ok && isArrayAlgorithm(normal)
}

func borrowedArrayBase(e Expression) int {
	return arrayAlgorithmArity(strings.TrimPrefix(e.Op, "borrowed-")) - 1
}

func borrowedArraySignature(function Function, e Expression, functions map[string]Function) ([]Type, Type, error) {
	f, ok := functions[e.Target]
	if f.MustUseResult || f.hasParameterInvariants() {
		return nil, "", fmt.Errorf("borrowed array callback cannot preserve @must_use or @invariant on %s", f.Name)
	}
	if !ok || f.ExportC || f.ForeignCPP != nil || f.Throws || len(e.TypeArguments) != len(f.TypeParameters) {
		return nil, "", fmt.Errorf("borrowed array callback requires an ordinary nonthrowing target with matching type arguments")
	}
	substitutions := map[string]Type{}
	for i, t := range e.TypeArguments {
		if !genericFunctionValueArgument(t) || !satisfiesTypeParameterConstraint(function, t, f.TypeParameters[i].Constraint) {
			return nil, "", fmt.Errorf("borrowed array callback requires closed copy-value specializations satisfying its constraints")
		}
		substitutions[f.TypeParameters[i].Name] = t
	}
	params := make([]Type, len(f.Parameters))
	for i, p := range f.Parameters {
		params[i] = substituteType(p.Type, substitutions)
	}
	return params, substituteType(f.Result, substitutions), nil
}

// Reuse the ordinary algorithm's visible signature checks without inventing a
// function-pointer ABI for its private receiver parameters.
func borrowedArrayDescriptor(e Expression, params []Type, result Type) Expression {
	base := borrowedArrayBase(e)
	captures := len(e.Arguments) - base
	normal := Expression{Op: strings.TrimPrefix(e.Op, "borrowed-"), Type: e.Type}
	normal.Arguments = []Expression{e.Arguments[0], {Op: "function-ref", Type: FunctionType(params[captures:], result)}}
	if base == 2 {
		normal.Arguments = append(normal.Arguments, e.Arguments[1])
	}
	return normal
}

func validateBorrowedArrayAlgorithm(function Function, e Expression, functions map[string]Function) error {
	if e.Name != "" || e.Operator != "" || e.Value != "" || e.Intrinsic != "" || e.SnapshotArguments || len(e.Fields) != 0 {
		return fmt.Errorf("borrowed array callback cannot carry unrelated metadata")
	}
	base := borrowedArrayBase(e)
	if len(e.Arguments) <= base {
		return fmt.Errorf("borrowed array callback requires input and a receiver environment")
	}
	params, result, err := borrowedArraySignature(function, e, functions)
	if err != nil {
		return err
	}
	captures := len(e.Arguments) - base
	if len(params) <= captures {
		return fmt.Errorf("borrowed array callback visible parameter count mismatch")
	}
	f := functions[e.Target]
	borrowed := false
	for i, p := range f.Parameters {
		if i < captures && p.NoConsume {
			a := e.Arguments[base+i]
			if !isOwnedRecord(params[i]) || a.Op != "variable" || a.Type != params[i] || (p.Ownership != OwnershipBorrow && p.Ownership != OwnershipBorrowMut) {
				return fmt.Errorf("borrowed array callback receiver requires a stable NoConsume owning record")
			}
			borrowed = true
		} else {
			if p.NoConsume || !orderedOwnerCopyType(params[i]) || !snapshotCopyParameter(p, len(f.TypeParameters) != 0) {
				return fmt.Errorf("borrowed array callback value parameters require independent copyable values")
			}
			if i < captures && e.Arguments[base+i].Type != params[i] {
				return fmt.Errorf("borrowed array callback capture type mismatch")
			}
		}
	}
	if !borrowed || result != TypeVoid && !orderedOwnerCopyType(result) {
		return fmt.Errorf("borrowed array callback requires a receiver and independent results")
	}
	for i, a := range e.Arguments {
		if i >= base && f.Parameters[i-base].NoConsume {
			continue
		}
		if !orderedOwnerCopyType(a.Type) {
			return fmt.Errorf("borrowed array callback operands require independent copy-value storage")
		}
	}
	return validateArrayAlgorithmForFunction(function, borrowedArrayDescriptor(e, params, result))
}

func borrowedArrayParameter(e Expression, index int, functions map[string]Function) (Value, bool) {
	base := borrowedArrayBase(e)
	f, ok := functions[e.Target]
	if !ok || index < base || index-base >= len(f.Parameters) {
		return Value{}, false
	}
	return f.Parameters[index-base], true
}

func borrowedArrayOrder(e Expression) []int {
	base := borrowedArrayBase(e)
	order := []int{0}
	for i := base; i < len(e.Arguments); i++ {
		order = append(order, i)
	}
	if base == 2 {
		order = append(order, 1)
	}
	return order
}

func moduleUsesBorrowedArrayAlgorithms(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if borrowedArrayAlgorithm(e.Op) {
				found = true
			}
		})
	}
	return found
}
