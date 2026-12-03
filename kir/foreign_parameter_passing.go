package kir

import "fmt"

// References borrow wrapper-local value snapshots, never caller-owned storage.
// NoEscape is a trusted external promise, not an inferred or verified fact.
func validateForeignParameterPassing(function Function) error {
	contract := function.ForeignCPP
	if len(contract.ParameterPassing) != 0 && len(contract.ParameterPassing) != len(function.Parameters) {
		return fmt.Errorf("parameter passing modes must match parameter count")
	}
	borrowed := foreignOutResultMode(contract.ResultPassing) || foreignInOutResultMode(contract.ResultPassing)
	for i, mode := range contract.ParameterPassing {
		switch mode {
		case "value":
		case "const-ref":
			borrowed = true
		case "rvalue-ref", "const-rvalue-ref":
			if !NativeSnapshotType(function.Parameters[i].Type) {
				return fmt.Errorf("%s requires a bounded scalar, enum or fixed-array snapshot", mode)
			}
			borrowed = true
		case "value-const-pointer", "optional-value-const-pointer", "array-const-pointer", "optional-array-const-pointer", "optional-array-const-buffer":
			if !foreignPointerParameterType(function.Parameters[i].Type, mode) {
				return fmt.Errorf("%s requires a fixed-width integer, optional integer record, or flat fixed-integer array matching the mode", mode)
			}
			borrowed = true
		case "const-buffer":
			if !foreignConstBufferType(function.Parameters[i].Type) {
				return fmt.Errorf("const-buffer requires a fixed array of scalar elements")
			}
			borrowed = true
		case "array-value", "array-const-ref", "array-const-span", "array-const-span-fixed":
			if !foreignArrayValueType(function.Parameters[i].Type) {
				return fmt.Errorf("%s requires a supported fixed-array value", mode)
			}
			if mode != "array-value" {
				borrowed = true
			}
		case "const-span", "const-span-fixed":
			if _, _, ok := ArrayInfo(function.Parameters[i].Type); !ok {
				return fmt.Errorf("%s requires a fixed-array parameter", mode)
			}
			borrowed = true
		case "string-view", "string-const-ref", "string-value", "c-string", "string-buffer", "string-rvalue-ref", "string-const-rvalue-ref", "string-view-const-ref", "string-view-rvalue-ref", "string-view-const-rvalue-ref":
			if function.Parameters[i].Type != TypeString {
				return fmt.Errorf("%s requires a string parameter", mode)
			}
			if mode != "string-value" {
				borrowed = true
			}
		default:
			return fmt.Errorf("unsupported native parameter passing mode")
		}
	}
	if borrowed && !contract.NoEscape {
		return fmt.Errorf("borrowed native parameters require a trusted noEscape contract")
	}
	if !borrowed && contract.NoEscape {
		return fmt.Errorf("noEscape requires a borrowed native parameter")
	}
	return nil
}
