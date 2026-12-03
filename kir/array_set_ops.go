package kir

import (
	"fmt"
	"strings"
)

func arraySetOperation(op string) bool {
	switch op {
	case "array-distinct", "array-union", "array-intersection", "array-difference":
		return true
	}
	return false
}

func moduleUsesArraySets(module Module) bool {
	used := false
	for _, f := range module.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			used = used || arraySetOperation(e.Op) || e.Op == "array-distinctBy" || e.Op == "borrowed-array-distinctBy"
		})
	}
	return used
}

func arraySetKeyType(f Function, key Type) bool {
	if _, symbolic := parameterTypeName(key); symbolic {
		return satisfiesIntegerConstraint(f, key, "integer")
	}
	return mapKeyType(key)
}

func validateArraySetOperation(f Function, e Expression) error {
	arity := 2
	if e.Op == "array-distinct" {
		arity = 1
	}
	if len(e.Arguments) != arity || e.Name != "" || e.Target != "" || e.Value != "" ||
		e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array set operation requires its array operands without unrelated metadata")
	}
	element, ok := valueArrayElement(e.Arguments[0].Type)
	if !ok || !arraySetKeyType(f, element) || e.Type != DynamicArrayType(element) {
		return fmt.Errorf("array set operation requires supported Map key elements and a matching owning result")
	}
	if arity == 2 {
		right, ok := valueArrayElement(e.Arguments[1].Type)
		if !ok || right != element {
			return fmt.Errorf("array set operation requires equal element types")
		}
	}
	return nil
}

// Match Map's native enum equality by hashing scalars of the underlying type.
func cppArraySetKeyType(key Type) string {
	typ := cppType(key)
	if isNativeEnum(key) {
		return "std::underlying_type_t<" + typ + ">"
	}
	return typ
}

func cppArraySetKey(key Type, value string) string {
	if isNativeEnum(key) {
		return "static_cast<" + cppArraySetKeyType(key) + ">(" + value + ")"
	}
	return value
}

func emitCPPArraySetOperation(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	leftBorrow := stageCPPValueInput(&out, e, 0, "kir_set_left", args[0])
	var rightBorrow bool
	if len(args) == 2 {
		rightBorrow = stageCPPValueInput(&out, e, 1, "kir_set_right", args[1])
	}
	element, _ := valueArrayElement(e.Arguments[0].Type)
	fmt.Fprintf(&out, "std::unordered_set<%s> kir_set_seen; %s kir_set_out; ", cppArraySetKeyType(element), cppType(e.Type))

	if e.Op == "array-intersection" || e.Op == "array-difference" {
		fmt.Fprintf(&out, "for (auto&& kir_set_item : kir_set_right) { kir_set_seen.insert(%s); } ",
			cppArraySetKey(element, cppMovePrivateValue("kir_set_item", rightBorrow)))
	}
	key := cppArraySetKey(element, "kir_set_item")
	accept := "kir_set_seen.insert(" + key + ").second"
	if e.Op == "array-intersection" {
		accept = "kir_set_seen.erase(" + key + ") != 0"
	}
	fmt.Fprintf(&out, "for (auto&& kir_set_item : kir_set_left) { if (%s) kir_set_out.push_back(%s); } ",
		accept, cppMovePrivateValue("kir_set_item", leftBorrow))
	if e.Op == "array-union" {
		fmt.Fprintf(&out, "for (auto&& kir_set_item : kir_set_right) { if (%s) kir_set_out.push_back(%s); } ",
			accept, cppMovePrivateValue("kir_set_item", rightBorrow))
	}
	out.WriteString("return kir_set_out; }())")
	return out.String()
}
