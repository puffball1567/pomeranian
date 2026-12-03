package kir

import (
	"fmt"
	"slices"
)

// Origins are immutable, sorted possible-owner sets. Selection keeps both
// alternatives observed: runtime branch choice never weakens lexical checking.
type referenceOrigins []string

func scalarReferenceRoots(e Expression, flow *ownershipFlow) (referenceOrigins, error) {
	switch e.Op {
	case "ref-nil":
		return nil, nil
	case "ref-new":
		root, stable := scalarReferenceOwnerRoot(e.Arguments[0])
		if stable {
			return referenceOrigins{root.Name}, nil
		}
	case "variable":
		root, ok := flow.references[e.Name]
		if ok {
			return root, nil
		}
	case "select":
		if len(e.Arguments) == 3 && isScalarRef(e.Type) {
			left, err := scalarReferenceRoots(e.Arguments[1], flow)
			if err != nil {
				return nil, err
			}
			right, err := scalarReferenceRoots(e.Arguments[2], flow)
			if err != nil {
				return nil, err
			}
			joined := append(slices.Clone(left), right...)
			slices.Sort(joined)
			return slices.Compact(joined), nil
		}
	}
	return nil, fmt.Errorf("Ref initializer requires null, boxRef with a stable owner, an existing reference or a conditional selection")
}

func validateOwnerNotObserved(name string, flow *ownershipFlow) error {
	for _, roots := range flow.references {
		if slices.Contains(roots, name) {
			return fmt.Errorf("owner %s has a live read-only reference; mutation or transfer is forbidden until that scope ends", name)
		}
	}
	return nil
}
