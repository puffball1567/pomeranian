package kir

import (
	"fmt"
	"strings"
)

// Call operands follow Go's ordered-call evaluation: nested calls are evaluated
// before the surrounding arithmetic (which may trap). Logical operators form
// conditional evaluation boundaries and must never have their RHS hoisted.
// Concrete value operands are snapshotted. Existing owner bindings use
// references; independent owners use materialized locals. Both retain the
// callee's checked borrow/consume mode.
func emitCPPCallArguments(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	var body strings.Builder
	spec := " noexcept"
	if e.Op == "call" && functions[e.Target].Throws {
		spec = ""
	}
	fmt.Fprintf(&body, "([&]()%s -> %s { ", spec, cppType(e.Type))
	args := make([]string, len(e.Arguments))
	start := 0
	if e.Op == "indirect-call" {
		callee, err := emitCPPExpressionWithEffects(e.Arguments[0], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		body.WriteString("auto kir_selected = " + callee + "; ")
		args[0], start = "kir_selected", 1
	}
	local := make(map[string]string, len(bindings))
	for name, value := range bindings {
		local[name] = value
	}
	serial := 0
	var stage func(Expression) (Expression, error)
	stage = func(a Expression) (Expression, error) {
		if cppOrderedOperand(a) {
			value, err := emitCPPExpressionWithEffects(a, bindings, functions, effects)
			if err != nil {
				return Expression{}, err
			}
			name := fmt.Sprintf("kir_ordered%d", serial)
			serial++
			fmt.Fprintf(&body, "auto %s = %s; ", name, value)
			key := "@" + name // Emitter-local binding, outside the KIR identifier space.
			local[key] = name
			return Expression{Op: "variable", Name: key, Type: a.Type}, nil
		}
		children := make([]Expression, len(a.Arguments))
		for i, child := range a.Arguments {
			var err error
			children[i], err = stage(child)
			if err != nil {
				return Expression{}, err
			}
		}
		a.Arguments = children
		return a, nil
	}
	actuals := make([]Expression, len(e.Arguments))
	stableOwners := cppStableOwnerCallArguments(e, functions)
	for i := start; i < len(e.Arguments); i++ {
		var err error
		actuals[i], err = stage(e.Arguments[i])
		if err != nil {
			return "", err
		}
	}
	for i := start; i < len(e.Arguments); i++ {
		value, err := emitCPPExpressionWithEffects(actuals[i], local, functions, effects)
		if err != nil {
			return "", err
		}
		args[i] = fmt.Sprintf("kir_operand%d", i)
		if stableOwners && stableOwnerArgumentType(e.Arguments[i].Type) {
			fmt.Fprintf(&body, "auto& %s = %s; ", args[i], value)
		} else {
			fmt.Fprintf(&body, "auto %s = %s; ", args[i], value)
		}
	}
	operation := e
	if stableOwners {
		// The consumed object is the materialized local, even when the source
		// operand was a factory or selection. Move it only at the checked call.
		operation.Arguments = actuals
	}
	value, err := emitCPPExpressionOperation(operation, bindings, functions, args)
	if err != nil {
		return "", err
	}
	body.WriteString("return " + value + "; }())")
	return body.String(), nil
}

func needsCPPCallArguments(e Expression) bool {
	if e.Op != "call" && e.Op != "indirect-call" && e.Op != "minmax" {
		return false
	}
	for _, a := range e.Arguments {
		if !cppValueSequenceArgument(a) {
			return false
		}
	}
	var ordered func(Expression) bool
	ordered = func(a Expression) bool {
		if cppOrderedOperand(a) {
			return true
		}
		for _, child := range a.Arguments {
			if ordered(child) {
				return true
			}
		}
		return false
	}
	for _, a := range e.Arguments {
		if ordered(a) {
			return true
		}
	}
	return false
}

func cppOrderedOperand(e Expression) bool {
	if boundedBoxScalarArgument(e) || scalarBoxSnapshotOperand(e) || ownerCallRValue(e) {
		return true
	}
	return e.Op == "call" || e.Op == "indirect-call" || e.Op == "minmax" || e.Op == "select" || e.Op == "function-coalesce" || e.Op == "binary" && (e.Operator == "&&" || e.Operator == "||")
}
