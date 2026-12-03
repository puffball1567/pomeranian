package kir

import (
	"strings"
	"testing"
)

func TestGenericOwnerArguments(t *testing.T) {
	for _, owner := range []Type{OwnedScalarType(TypeI64), RecordType([]RecordField{{"owner", OwnedScalarType(TypeBool)}}), BoundedBoxType(TypeI64), NativeObjectType("object.hpp", "Object")} {
		for _, value := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeC64, TypeC128, TypeString, ArrayType(2, TypeI64), DynamicArrayType(TypeI64), MapType(TypeString, TypeI64), RecordType([]RecordField{{"value", TypeI64}}), FunctionType([]Type{TypeI64}, TypeI64)} {
			for _, mode := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipConsume} {
				f := Function{Symbol: "use", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Parameters: []Value{{Name: "p", Type: owner, Ownership: mode}, {Name: "value", Type: ParameterType("T")}}, Result: TypeI64}
				e := ownedCall("use", TypeI64, ownedVar("p", owner), ownedCall("step", value))
				e.TypeArguments = []Type{value}
				fs := map[string]Function{"use": f, "step": {Symbol: "step", Result: value}}
				if !cppStableOwnerCallArguments(e, fs) {
					t.Fatal("closed copy specialization rejected", owner, value, mode)
				}
				code, err := emitCPPExpressionWithEffects(e, map[string]string{"p": "owner"}, fs, map[string]bool{"step": true})
				if err != nil || !strings.Contains(code, "auto& kir_operand0 = owner;") || !strings.Contains(code, "use<"+cppType(value)+">") {
					t.Fatal("generic reference staging lost", err, code)
				}
				if strings.Contains(code, "std::move(kir_operand0)") != (mode == OwnershipConsume) {
					t.Fatal("specialization changed owner transfer", code)
				}
			}
		}
	}
}

func TestGenericOwnerArgumentBoundaries(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	f := Function{Symbol: "use", TypeParameters: []TypeParameter{{Name: "T", Constraint: "any"}}, Parameters: []Value{{Name: "p", Type: owner, Ownership: OwnershipBorrow}, {Name: "x", Type: ParameterType("T")}}, Result: TypeI64}
	for _, typ := range []Type{ParameterType("Missing"), ArrayType(0, ParameterType("Missing")), owner, BoundedBoxType(TypeI64), NativeObjectType("o.hpp", "Object"), ScalarRefType(TypeI64), TaskType(TypeI64), SharedBoxType(TypeI64), ChannelType(TypeI64), RecordType([]RecordField{{"p", owner}}), FunctionType([]Type{owner}, TypeI64)} {
		e := ownedCall("use", TypeI64, ownedVar("p", owner), ownedVar("x", typ))
		e.TypeArguments = []Type{typ}
		if cppStableOwnerCallArguments(e, map[string]Function{"use": f}) {
			t.Fatal("resource/symbolic specialization admitted", typ)
		}
	}
	e := ownedCall("use", TypeI64, ownedVar("p", owner), Expression{Op: "constant", Type: TypeI64, Value: "1"})
	e.TypeArguments = []Type{TypeI64}
	f.Parameters[0].Type = ParameterType("T")
	if cppStableOwnerCallArguments(e, map[string]Function{"use": f}) {
		t.Fatal("symbolic resource slot admitted")
	}
	f.Parameters[0].Type = owner
	e.Arguments[0] = ownedNew(e.Arguments[1])
	if !cppStableOwnerCallArguments(e, map[string]Function{"use": f}) {
		t.Fatal("closed generic temporary owner rejected")
	}
}
