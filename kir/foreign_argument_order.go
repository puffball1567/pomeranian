package kir

import "fmt"

// Order indexes the fully expanded native argument list, not source parameters.
// Apply only after validating the input/output contracts so expansion is known.
func foreignNativeArity(function Function) int {
	f := function.ForeignCPP
	n := len(function.Parameters)
	for _, mode := range f.ParameterPassing {
		if mode == "const-buffer" || mode == "string-buffer" || mode == "optional-array-const-buffer" {
			n++
		}
	}
	if foreignInOutBaseMode(f.ResultPassing) == "inout-buffer" {
		n++
	}
	if foreignOutFieldsMode(f.ResultPassing) {
		n += len(f.OutputFields)
		for _, mode := range f.OutputPassing {
			if mode == "buffer" {
				n++
			}
		}
	} else if foreignOutBufferMode(f.ResultPassing) {
		n += 2
	} else if foreignOutResultMode(f.ResultPassing) {
		n++
	}
	return n
}

func validateForeignArgumentOrder(function Function) error {
	order := function.ForeignCPP.NativeArgumentOrder
	if len(order) == 0 {
		return nil
	}
	n := foreignNativeArity(function)
	if len(order) != n {
		return fmt.Errorf("nativeArgumentOrder must contain all %d expanded arguments", n)
	}
	seen := make([]bool, n)
	for _, index := range order {
		if index < 0 || index >= n || seen[index] {
			return fmt.Errorf("nativeArgumentOrder must be a permutation of 0..%d", n-1)
		}
		seen[index] = true
	}
	return nil
}

func cppForeignArgumentOrder(order []int, types, args []string) ([]string, []string) {
	if len(order) == 0 {
		return types, args
	}
	orderedTypes, orderedArgs := make([]string, len(order)), make([]string, len(order))
	for i, index := range order {
		orderedTypes[i] = types[index]
		orderedArgs[i] = args[index]
	}
	return orderedTypes, orderedArgs
}
