package kir

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ArrayType describes a fixed-length array of value elements. Length
// is restricted to the portable signed-32-bit range. Storage feasibility and
// target stack limits remain separate build constraints.
func ArrayType(length uint64, element Type) Type {
	return Type(fmt.Sprintf("array:%d:%s", length, element))
}

func ArrayInfo(typ Type) (uint64, Type, bool) {
	length, element, ok := arrayDescriptor(typ)
	if !ok {
		return 0, "", false
	}
	if nativeStructArrayElement(typ) != "" {
		if !nativeStructArrayValue(typ) {
			return 0, "", false
		}
	} else if !validArrayElementType(element) {
		return 0, "", false
	}
	return length, element, true
}

func arrayDescriptor(typ Type) (uint64, Type, bool) {
	body, ok := strings.CutPrefix(string(typ), "array:")
	if !ok {
		return 0, "", false
	}
	text, element, ok := strings.Cut(body, ":")
	length, err := strconv.ParseUint(text, 10, 32)
	if !ok || err != nil || length > math.MaxInt32 || strconv.FormatUint(length, 10) != text || element == "" {
		return 0, "", false
	}
	return length, Type(element), true
}

func validArrayElementType(typ Type) bool {
	_, parameter := parameterTypeName(typ)
	return parameter || isNativeEnum(typ) || typ == TypeString || isRuntimeType(typ) || isComplex(typ) || isDynamicArray(typ) && !isOwnedArray(typ) || isMap(typ) || isArray(typ) || isRecord(typ) && !isOwnedRecord(typ) || isFunctionValue(typ)
}

func isArray(typ Type) bool {
	_, _, ok := ArrayInfo(typ)
	return ok
}

func valueArrayElement(typ Type) (Type, bool) {
	if element, ok := DynamicArrayInfo(typ); ok {
		return element, true
	}
	_, element, ok := ArrayInfo(typ)
	return element, ok
}

func moduleUsesArrays(module Module) bool {
	found := false
	var contains func(Type) bool
	contains = func(typ Type) bool {
		if payload, ok := taskElement(typ); ok {
			return contains(payload)
		}
		if payload, ok := channelElement(typ); ok {
			return contains(payload)
		}
		if _, value, ok := MapInfo(typ); ok {
			return contains(value)
		}
		if element, ok := DynamicArrayInfo(typ); ok {
			return contains(element)
		}
		if isArray(typ) {
			return true
		}
		if params, result, ok := FunctionInfo(typ); ok {
			if contains(result) {
				return true
			}
			for _, p := range params {
				if contains(p) {
					return true
				}
			}
		}
		return false
	}
	for _, typ := range moduleRecordTypes(module) {
		fields, _ := RecordInfo(typ)
		for _, field := range fields {
			found = found || contains(field.Type)
		}
	}
	for _, f := range module.Functions {
		found = found || contains(f.Result)
		for _, p := range f.Parameters {
			found = found || contains(p.Type)
		}
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || contains(e.Type)
			for _, typ := range e.TypeArguments {
				found = found || contains(typ)
			}
		})
		var declarations func([]Statement)
		declarations = func(body []Statement) {
			for _, s := range body {
				found = found || contains(s.Type)
				for _, nested := range statementBodies(s) {
					declarations(nested)
				}
			}
		}
		declarations(f.Body)
	}
	return found
}
