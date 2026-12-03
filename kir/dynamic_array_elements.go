package kir

import "strings"

// This recognizes storage shapes, not a generic ownership proof. Symbolic
// aggregate/container leaves are independently checked against enclosing
// function constraints by validateFunctionDynamicElements.
func dynamicArrayValueElement(t Type, depth int) bool {
	if depth > 32 {
		return false
	}
	if isNativeEnum(t) || isRuntimeType(t) || t == TypeString {
		return true
	}
	if _, parameter := parameterTypeName(t); parameter {
		return true
	}
	// Inspect the raw container tag here to retain this traversal's depth budget.
	if element, ok := strings.CutPrefix(string(t), "dynamic:"); ok {
		return dynamicArrayValueElement(Type(element), depth+1)
	}
	// Parse the raw Map tag rather than calling MapInfo: resetting depth at
	// each nested table would let Map chains bypass the value-shape budget.
	if strings.HasPrefix(string(t), "map:") {
		_, value, ok := storageMapShape(t)
		return ok && dynamicArrayValueElement(value, depth+1)
	}
	if parameters, result, ok := storageFunctionShape(t); ok {
		for _, parameter := range parameters {
			if !dynamicArrayValueElement(parameter, depth+1) {
				return false
			}
		}
		return result == TypeVoid || dynamicArrayValueElement(result, depth+1)
	}
	if element, ok := storageArrayElement(t); ok {
		return dynamicArrayValueElement(element, depth+1)
	}
	if fields, ok := storageRecordFields(t); ok {
		for _, field := range fields {
			if !dynamicArrayValueElement(field.Type, depth+1) {
				return false
			}
		}
		return true
	}
	return false
}
