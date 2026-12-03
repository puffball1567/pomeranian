package kir

import (
	"fmt"
	"strings"
)

func emitGoValuePath(s Statement, bindings map[string]string, functions map[string]Function) (string, error) {
	target, typ := bindings[s.Name], s.Type
	for _, step := range s.Path {
		if step.Index != nil {
			index, err := emitGoExpression(*step.Index, bindings, functions)
			if err != nil {
				return "", err
			}
			target += "[" + index + "]"
		} else {
			slot, _, _ := RecordFieldInfo(typ, step.Field)
			target += "." + recordSlot(slot)
		}
		typ, _ = valueStepType(typ, step)
	}
	rhs, err := emitGoExpression(*s.Value, bindings, functions)
	if err != nil {
		return "", err
	}
	if s.Operator != "<<" && s.Operator != ">>" {
		rhs = goCoerce(typ, s.Value.Type, rhs)
	}
	op := "="
	if s.Op == "value-update" {
		op = s.Operator + "="
	}
	return target + " " + op + " " + rhs, nil
}

// Selectors are staged without accessing storage. The caller chooses when to
// evaluate the RHS, then uses the checked address; no aggregate copy is needed.
func emitCPPValueAddress(typ Type, target string, path []ValueStep, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, string, error) {
	var staging strings.Builder
	for i, step := range path {
		if step.Index != nil {
			index, err := emitCPPExpressionWithEffects(*step.Index, bindings, functions, effects)
			if err != nil {
				return "", "", err
			}
			name := fmt.Sprintf("kir_selector%d", i)
			fmt.Fprintf(&staging, "auto %s = %s; ", name, index)
			target = "kir_array_at(" + target + ", " + name + ")"
		} else {
			slot, _, _ := RecordFieldInfo(typ, step.Field)
			target = "(" + target + ")." + recordSlot(slot)
		}
		typ, _ = valueStepType(typ, step)
	}
	return staging.String(), target, nil
}

func emitCPPValueWrite(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	staging, target, err := emitCPPValueAddress(s.Type, bindings[s.Name], s.Path, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	rhs, err := emitCPPExpressionWithEffects(*s.Value, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	element, _ := valuePathElement(s.Type, s.Path)
	if s.Op == "value-set" && isOwnedRecord(s.Type) && (isOwnedScalar(element) || isOwnedArray(element)) {
		return emitCPPOwnedFieldReplacement(target, element, *s.Value, rhs), nil
	}
	if s.Op == "value-set" {
		return "{ " + staging + cppType(element) + " kir_rhs = " + cppCoerce(element, s.Value.Type, rhs) + "; " + target + " = kir_rhs; }", nil
	}
	updated, err := emitCPPUpdateValue(element, s.Operator, *s.Value)
	if err != nil {
		return "", err
	}
	return "{ " + staging + "auto kir_rhs = " + rhs + "; auto& kir_current = " + target + "; kir_current = " + updated + "; }", nil
}

func emitCPPMixedRead(e, base Expression, path []ValueStep, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	value, err := emitCPPExpressionWithEffects(base, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	staging, target, err := emitCPPValueAddress(base.Type, "kir_base", path, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	// auto&& retains the original value or extends a returned temporary only
	// until the checked read completes. The lambda returns a value, never a ref.
	return "([&]() noexcept -> " + cppType(e.Type) + " { auto&& kir_base = " + value + "; " + staging + "return " + target + "; }())", nil
}
