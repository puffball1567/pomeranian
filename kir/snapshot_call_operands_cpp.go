package kir

import (
	"fmt"
	"strings"
)

// Shared staging for the leading-receiver and borrowed-environment profiles.
// Root identity is retained immediately; projected fields are selected after
// independent argument evaluation, without copying or partially moving roots.
func emitCPPSnapshotOperands(e Expression, first int, body *strings.Builder, bindings map[string]string, functions map[string]Function, effects map[string]bool) ([]string, []Expression, string, error) {
	args := make([]string, len(e.Arguments))
	operation := e
	operation.Arguments = append([]Expression(nil), e.Arguments...)
	var fields strings.Builder
	for i := first; i < len(e.Arguments); i++ {
		a := e.Arguments[i]
		mode := functions[e.Target].Parameters[i].Ownership
		if projectedSnapshotOwner(a, mode) || materializedSnapshotField(a, mode) {
			root := a.Arguments[0]
			base, err := emitCPPExpressionWithEffects(root, bindings, functions, effects)
			if err != nil {
				return nil, nil, "", err
			}
			name := fmt.Sprintf("kir_snapshot%d", i)
			rootName := fmt.Sprintf("kir_root%d", i)
			if root.Op == "variable" {
				fmt.Fprintf(body, "auto& %s = %s; ", rootName, base)
			} else {
				fmt.Fprintf(body, "auto %s = %s; ", rootName, base)
			}
			index, _, ok := RecordFieldInfo(root.Type, a.Name)
			if !ok {
				return nil, nil, "", fmt.Errorf("snapshot field is not present in its retained record")
			}
			// Select the member after independent arguments finish, including
			// any permitted replacement of the original record's field.
			fmt.Fprintf(&fields, "auto& %s = %s.%s; ", name, rootName, recordSlot(index))
			args[i] = name
			operation.Arguments[i] = Expression{Op: "variable", Name: "@" + name, Type: a.Type}
			continue
		}
		value, err := emitCPPExpressionWithEffects(a, bindings, functions, effects)
		if err != nil {
			return nil, nil, "", err
		}
		name := fmt.Sprintf("kir_snapshot%d", i)
		named := namedSnapshotOwner(a, functions[e.Target].Parameters[i].Ownership)
		if named {
			fmt.Fprintf(body, "auto& %s = %s; ", name, value)
		} else {
			fmt.Fprintf(body, "auto %s = %s; ", name, value)
		}
		if named || snapshotOwnerTemporary(a, functions[e.Target].Parameters[i].Ownership) {
			// An owning local stays mutable for borrow-mut. The ordinary call
			// operation moves it only when this parameter consumes ownership.
			args[i] = name
			operation.Arguments[i] = Expression{Op: "variable", Name: "@" + name, Type: a.Type}
		} else {
			args[i] = "std::move(" + name + ")"
		}
	}
	return args, operation.Arguments, fields.String(), nil
}
