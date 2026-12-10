package kir

import "fmt"

// A closed worker graph admits copied data and synchronized capabilities,
// not borrowed references, native mutable state or nested tasks. Checked after all
// ordinary KIR bodies, including unreachable branches, have been validated.
func validateTaskWorkers(module Module, functions map[string]Function) error {
	var roots []string
	for _, f := range module.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if e.Op == "task-start" {
				roots = append(roots, e.Arguments[0].Target)
			}
		})
	}
	seen := map[string]bool{}
	for len(roots) != 0 {
		name := roots[len(roots)-1]
		roots = roots[:len(roots)-1]
		if seen[name] {
			continue
		}
		seen[name] = true
		f := functions[name]
		if f.Throws || bodyUsesSourceErrors(f.Body) || f.ForeignCPP != nil || len(f.TypeParameters) != 0 || f.Result != TypeVoid && !taskData(f.Result) {
			return fmt.Errorf("task worker graph requires ordinary nongeneric data functions: %s", f.Name)
		}
		for _, p := range f.Parameters {
			if !taskWorkerValue(p.Type) || p.Ownership != OwnershipValue {
				return fmt.Errorf("task worker parameters must be copied data or synchronized handles: %s", f.Name)
			}
		}
		var failure error
		var body func([]Statement)
		body = func(statements []Statement) {
			for _, s := range statements {
				if s.Op == "trap" {
					failure = fmt.Errorf("task workers cannot terminate the process explicitly: %s", f.Name)
				}
				if s.Type != "" && !taskWorkerValue(s.Type) {
					failure = fmt.Errorf("task worker locals require copied data or synchronized handles: %s", f.Name)
				}
				for _, nested := range statementBodies(s) {
					body(nested)
				}
			}
		}
		body(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			if failure != nil {
				return
			}
			if e.Type != TypeVoid && e.Type != TypeConstBool && e.Type != TypeConstInt && !taskWorkerValue(e.Type) {
				failure = fmt.Errorf("task worker expressions require copied data or synchronized handles: %s", f.Name)
				return
			}
			if atomicOperation(e.Op) {
				return
			}
			switch e.Op {
			case "constant", "variable", "convert", "unary", "binary", "select", "minmax", "bit-count", "bit-transform", "bit-shape", "saturating-add", "saturating-sub", "saturating-mul":
			case "bit-cast", "float-classify", "float-neighbor":
			case "channel-new", "channel-nil", "channel-has", "channel-send", "channel-receive", "channel-close", "record-field":
			case "record-new", "record-merge", "array-new", "array-index", "array-len":
			case "call":
				if len(e.TypeArguments) != 0 {
					failure = fmt.Errorf("task worker generic calls are not connected: %s", f.Name)
					return
				}
				roots = append(roots, e.Target)
			default:
				if !taskWorkerNumericOperation(e.Op) {
					failure = fmt.Errorf("task worker operation %s is outside the closed communication profile: %s", e.Op, f.Name)
				}
			}
		})
		if failure != nil {
			return failure
		}
	}
	return nil
}
