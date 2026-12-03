package kir

import (
	"fmt"
	"strings"
)

// Staging evaluates each index once without performing an array access yet.
// The caller evaluates the RHS before using the returned checked address.
func emitCPPArrayAddress(s Statement, bindings map[string]string, functions map[string]Function, effects map[string]bool, padding string) (string, string, error) {
	var staging strings.Builder
	indices := arrayWriteIndices(s)
	target := bindings[s.Name]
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
	}
	return staging.String(), target, nil
}

// Flatten contiguous nested reads so all index calls run before bounds checks,
// and intermediate subarrays stay references instead of becoming value copies.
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
	for i := len(indices) - 1; i >= 0; i-- {
		index, err := emitCPPExpressionWithEffects(indices[i], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("kir_index%d", len(indices)-1-i)
		fmt.Fprintf(&body, "auto %s = %s; ", name, index)
		target = "kir_array_at(" + target + ", " + name + ")"
	}
	body.WriteString("return " + target + "; }())")
	return body.String(), nil
}
