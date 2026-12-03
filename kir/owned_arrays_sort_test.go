package kir

import (
	"strings"
	"testing"
)

func ownedArraySortModule(op string, indexed bool) Module {
	m := ownedArrayModule()
	cb := Function{Name: "SortCallback", Symbol: "sort_callback", Result: TypeI64, Parameters: []Value{{Name: "a", Type: TypeI64}}}
	value := ownedVar("a", TypeI64)
	params := []Type{TypeI64}
	if op == "dynamic-box-sort" {
		cb.Parameters = append(cb.Parameters, Value{Name: "b", Type: TypeI64})
		params = append(params, TypeI64)
		less := Expression{Op: "binary", Type: TypeBool, Operator: "<", Arguments: []Expression{value, ownedVar("b", TypeI64)}}
		more := less
		more.Operator = ">"
		value = selectValue(less, Expression{Op: "constant", Type: TypeI64, Value: "-1"}, selectValue(more, Expression{Op: "constant", Type: TypeI64, Value: "1"}, Expression{Op: "constant", Type: TypeI64, Value: "0"}))
	} else if indexed {
		cb.Parameters = append(cb.Parameters, Value{Name: "i", Type: TypeI64})
		params = append(params, TypeI64)
		value = Expression{Op: "binary", Type: TypeI64, Operator: "%", Arguments: []Expression{ownedVar("i", TypeI64), {Op: "constant", Type: TypeI64, Value: "3"}}}
	}
	cb.Body = []Statement{ownedReturn(value)}
	m.Functions = append(m.Functions, cb)
	f := &m.Functions[3]
	e := Expression{Op: op, Type: TypeI64, Arguments: []Expression{ownedVar("xs", f.Parameters[0].Type), {Op: "function-ref", Target: cb.Symbol, Type: FunctionType(params, cb.Result)}}}
	f.Result, f.Body = TypeI64, []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArraySortContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-sort", "dynamic-box-sort-by"} {
		for _, indexed := range []bool{false, true} {
			m := ownedArraySortModule(op, indexed)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(op, err)
			}
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != OwnershipBorrowMut {
				t.Fatal("sort must borrow mutably", op)
			}
			m.Functions[3].Parameters[0].Ownership = OwnershipBorrow
			if err := Validate(m); err == nil {
				t.Fatal("readonly sort accepted")
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool }, func(e *Expression) { e.Name = "unrelated" },
				func(e *Expression) {
					e.Arguments[1].Op = "variable"
					e.Arguments[1].Target = ""
					e.Arguments[1].Name = "nullable"
				},
				func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeF64) },
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed sort accepted", op)
				}
			}
		}
	}
}

func TestOwnedArraySortKeyTypes(t *testing.T) {
	enum := NativeEnumType("types.hpp", "api::Mode", TypeI64)
	for _, key := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool, TypeString, enum} {
		m := ownedArraySortModule("dynamic-box-sort-by", false)
		cb := &m.Functions[len(m.Functions)-1]
		cb.Result = key
		value := Expression{Op: "constant", Type: key, Value: "1"}
		if key == TypeBool {
			value.Value = "true"
		}
		if key == TypeString {
			value.Op, value.Value = "string-literal", "610062"
		}
		if key == enum {
			value = Expression{Op: "enum-from-value", Type: key, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "1"}}}
		}
		cb.Body = []Statement{ownedReturn(value)}
		m.Functions[3].Body[0].Value.Arguments[1].Type = FunctionType([]Type{TypeI64}, key)
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(key, err)
		}
		if key == enum && !strings.Contains(string(cpp), "kir_enum_builtin_comparisons<api::Mode>") {
			t.Fatal("enum ADL guard omitted")
		}
	}
}
