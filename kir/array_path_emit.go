package kir

import (
	"fmt"
	"strings"
)

// Staging evaluates each index once. Native struct paths also check each
// dimension before advancing to the next subscript.
func emitCPPArrayAddress(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool, padding string) (string, string, error) {
	var staging strings.Builder
	indices := arrayWriteIndices(s)
	target := bindings[s.Name]
	native := nativeStructArrayValue(s.Type)
	for i, index := range indices {
		value, err := emitCPPExpressionWithEffects(index, bindings, functions, effects)
		if err != nil {
			return "", "", err
		}
		name := "kir_index"
		if len(indices) > 1 {
			name = fmt.Sprintf("kir_index%d", i)
		}
		fmt.Fprintf(&staging, "%s  auto %s = %s;\n", padding, name, value)
		target = "kir_array_at(" + target + ", " + name + ")"
		if native {
			element := fmt.Sprintf("kir_element%d", i)
			fmt.Fprintf(&staging, "%s  auto& %s = %s;\n", padding, element, target)
			target = element
		}
	}
	return staging.String(), target, nil
}

// Flatten contiguous nested reads and keep intermediate subarrays by reference.
// Native struct arrays check each dimension as the subscript is evaluated.
func emitCPPNestedArrayRead(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	var indices []Expression
	base := e
	for base.Op == "array-index" {
		indices = append(indices, base.Arguments[1])
		base = base.Arguments[0]
	}
	value, err := emitCPPExpressionWithEffects(base, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	var body strings.Builder
	fmt.Fprintf(&body, "([&]() noexcept -> %s { auto&& kir_array = %s; ", cppType(e.Type), value)
	target := "kir_array"
	native := nativeStructArrayValue(base.Type)
	for i := len(indices) - 1; i >= 0; i-- {
		index, err := emitCPPExpressionWithEffects(indices[i], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("kir_index%d", len(indices)-1-i)
		fmt.Fprintf(&body, "auto %s = %s; ", name, index)
		target = "kir_array_at(" + target + ", " + name + ")"
		if native && i > 0 {
			element := fmt.Sprintf("kir_element%d", i)
			fmt.Fprintf(&body, "auto&& %s = %s; ", element, target)
			target = element
		}
	}
	body.WriteString("return " + target + "; }())")
	return body.String(), nil
}
