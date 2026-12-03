package kir

import (
	"fmt"
	"strings"
)

// The loop emitter only needs the callback arity; receiver parameters stay in
// the checked direct-target signature, outside the public function-value ABI.
func arrayCallbackParameterCount(e Expression, override []int) int {
	if len(override) != 0 {
		return override[0]
	}
	params, _, _ := FunctionInfo(e.Arguments[1].Type)
	return len(params)
}

func emitCPPBorrowedArray(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	params, result, err := borrowedArraySignature(Function{}, e, functions)
	if err != nil {
		return "", err
	}
	normal := borrowedArrayDescriptor(e, params, result)
	base := borrowedArrayBase(e)
	args := make([]string, len(e.Arguments)+1)
	f := functions[e.Target]
	callback := "&" + f.Symbol
	if len(e.TypeArguments) != 0 {
		types := make([]string, len(e.TypeArguments))
		for i, t := range e.TypeArguments {
			types[i] = cppType(t)
		}
		callback += "<" + strings.Join(types, ", ") + ">"
	}
	args[1] = callback
	var body strings.Builder
	fmt.Fprintf(&body, "([&]() -> %s { ", cppType(e.Type))
	for _, i := range borrowedArrayOrder(e) {
		value, err := emitCPPExpressionWithEffects(e.Arguments[i], bindings, functions, effects)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("kir_borrowed_array_%d", i)
		p, env := borrowedArrayParameter(e, i, functions)
		target := i + 1
		if i == 0 {
			target = 0
		}
		if env && p.NoConsume {
			fmt.Fprintf(&body, "auto& %s = %s; ", name, value)
			args[target] = "std::ref(" + name + ")"
		} else {
			fmt.Fprintf(&body, "auto %s = %s; ", name, value)
			args[target] = "std::move(" + name + ")"
		}
	}
	// The ordinary loop keeps the same capture positions, but its callback's
	// visible type contains only independently copyable element/accumulator slots.
	normal.Arguments = append(normal.Arguments, e.Arguments[base:]...)
	body.WriteString("return " + emitCPPArrayAlgorithm(normal, args, len(params)) + "; }())")
	return body.String(), nil
}
