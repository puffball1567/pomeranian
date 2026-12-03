package kir

import "fmt"

// Binding a whole named owner keeps its original storage. Borrows and final
// transfers start only after the independent argument expressions finish.
func namedSnapshotOwner(e Expression, mode OwnershipMode) bool {
	return e.Op == "variable" && ownerSelectionType(e.Type) &&
		(mode == OwnershipBorrow || mode == OwnershipBorrowMut || mode == OwnershipConsume)
}

func snapshotFinalOwnerOrder(e Expression, functions map[string]Function) []int {
	var final []int
	for i, a := range e.Arguments {
		if retainedSnapshotOwner(a, functions[e.Target].Parameters[i].Ownership) {
			final = append(final, i)
		}
	}
	return final
}

func validateSnapshotNamedOwners(e Expression, flow *ownershipFlow, functions map[string]Function) error {
	final := snapshotFinalOwnerOrder(e, functions)
	aliases := map[string]OwnershipMode{}
	for _, i := range final {
		a, mode := e.Arguments[i], functions[e.Target].Parameters[i].Ownership
		root := retainedSnapshotRoot(a)
		if err := validateOwnershipExpression(a, flow, functions); err != nil {
			return err
		}
		if prior, ok := aliases[root.Name]; ok && (exclusiveOwnership(prior) || exclusiveOwnership(mode)) {
			return fmt.Errorf("ownership alias %s is incompatible within one call", root.Name)
		}
		aliases[root.Name] = mode
		if mode == OwnershipBorrowMut {
			if err := validateMutableBorrow(root.Name, flow); err != nil {
				return err
			}
		}
		if mode == OwnershipConsume && (flow.modes[root.Name] == OwnershipBorrow || flow.modes[root.Name] == OwnershipBorrowMut) {
			return fmt.Errorf("borrowed value %s cannot be passed to consuming parameter", root.Name)
		}
	}
	for _, i := range final {
		if functions[e.Target].Parameters[i].Ownership == OwnershipConsume {
			flow.moved[e.Arguments[i].Name] = true
		}
	}
	return nil
}

// Value snapshots finish independently. Named owners, however, all participate
// in the same final invocation, so their aliases must be checked together.
func snapshotOwnerUses(e Expression, functions map[string]Function, visit func(Expression, OwnershipMode, map[string]OwnershipMode) error) (map[string]OwnershipMode, error) {
	var values []int
	order := snapshotOwnerCallOrder(e)
	if snapshotCapturedCall(e, functions) {
		order = capturedSnapshotValueOrder(e, functions)
	}
	for _, i := range order {
		if !retainedSnapshotOwner(e.Arguments[i], functions[e.Target].Parameters[i].Ownership) {
			values = append(values, i)
		}
	}
	combined, err := stagedValueOwnershipOrder(e, functions, values, visit)
	if err != nil {
		return nil, err
	}
	final := map[string]OwnershipMode{}
	for _, i := range snapshotFinalOwnerOrder(e, functions) {
		if err := visit(e.Arguments[i], functions[e.Target].Parameters[i].Ownership, final); err != nil {
			return nil, err
		}
	}
	for name, mode := range final {
		prior := combined[name]
		switch {
		case prior == OwnershipConsume || mode == OwnershipConsume:
			combined[name] = OwnershipConsume
		case prior == OwnershipBorrowMut || mode == OwnershipBorrowMut:
			combined[name] = OwnershipBorrowMut
		default:
			combined[name] = mode
		}
	}
	return combined, nil
}
