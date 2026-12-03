package kir

import (
	"strings"
	"testing"
)

func TestMapValidationAndEmission(t *testing.T) {
	keys := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString}
	values := append(append([]Type(nil), keys...), TypeF32, TypeF64)
	for _, k := range keys {
		for _, v := range values {
			typ := MapType(k, v)
			key, value, ok := MapInfo(typ)
			if !ok || key != k || value != v {
				t.Fatal("map type", typ)
			}
			empty := Expression{Op: "map-new", Type: typ}
			length := Expression{Op: "map-len", Type: TypeI64, Arguments: []Expression{empty}}
			m := Module{Version: Version, Name: "maps", Entry: "result", Memory: MemoryHosted, Functions: []Function{{Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{{Op: "return", Value: &length}}}}}
			if err := Validate(m); err != nil {
				t.Fatal(err)
			}
			cpp, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(cpp), "std::unordered_map<") {
				t.Fatal("map emission", err)
			}
			if _, err := EmitGo(m, "sample"); err == nil {
				t.Fatal("retained Go accepted Map")
			}
			m.Memory = ""
			if err := Validate(m); err == nil {
				t.Fatal("unhosted Map accepted")
			}
			operands := []Expression{empty, {Type: k}, {Type: v}}
			for _, op := range []string{"map-get", "map-has", "map-set", "map-delete", "map-len"} {
				count, result := 2, typ
				switch op {
				case "map-len":
					count, result = 1, TypeI64
				case "map-get":
					result = mapGetResult(v)
				case "map-has":
					result = TypeBool
				case "map-set":
					count = 3
				}
				e := Expression{Op: op, Type: result, Arguments: operands[:count]}
				if err := validateMap(e); err != nil {
					t.Fatal(err)
				}
				bad := e
				bad.Name = "bad"
				if validateMap(bad) == nil {
					t.Fatal("unrelated metadata accepted")
				}
				bad = e
				bad.Arguments = nil
				if validateMap(bad) == nil {
					t.Fatal("bad arity accepted")
				}
				bad = e
				bad.Type = TypeVoid
				if validateMap(bad) == nil {
					t.Fatal("bad result accepted")
				}
			}
		}
	}
	for _, typ := range []Type{"map:", "map:i64", "map:f64:i64", "map:void:i64", "map:i64:void", "map:i64:map:i64:owned:i64", "map:const-int:i64", "map:i64:array:2:owned:i64"} {
		if isMap(typ) || validFunctionType(typ, nil) {
			t.Fatal("invalid Map type accepted", typ)
		}
	}
}

func TestMapSignatureProfiles(t *testing.T) {
	for _, typ := range []Type{MapType(TypeI64, TypeI64), ArrayType(0, MapType(TypeI64, TypeI64)), RecordType([]RecordField{{"m", MapType(TypeString, TypeF32)}}), FunctionType([]Type{MapType(TypeString, TypeString)}, TypeVoid)} {
		zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
		m := Module{Version: Version, Name: "maps", Entry: "result", Memory: MemoryHosted, Functions: []Function{{Name: "Unused", Symbol: "unused", Result: TypeVoid, Parameters: []Value{{Name: "m", Type: typ}}}, {Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{{Op: "return", Value: &zero}}}}}
		if !moduleUsesMaps(m) || !typeUsesMaps(typ) {
			t.Fatal("signature traversal", typ)
		}
		if err := Validate(m); err != nil {
			t.Fatal(err)
		}
		m.Memory = ""
		if Validate(m) == nil {
			t.Fatal("dead signature silently adds heap")
		}
	}
	if !typeUsesStrings(MapType(TypeString, TypeI64)) || !typeUsesStrings(MapType(TypeI64, TypeString)) || !typeUsesFloating(MapType(TypeI64, TypeF32)) || comparableValueType(RecordType([]RecordField{{"m", MapType(TypeI64, TypeI64)}})) {
		t.Fatal("recursive profile")
	}
}

func TestMapStagingAndMoves(t *testing.T) {
	typ := MapType(TypeI64, TypeI64)
	input := Expression{Op: "variable", Type: typ, Name: "m"}
	key := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	get := Expression{Op: "map-get", Type: mapGetResult(TypeI64), Arguments: []Expression{input, key}}
	cpp := emitCPPMap(get, []string{"input()", "key()"})
	if !strings.Contains(cpp, "const auto& kir_map_arg0") || strings.Contains(cpp, "kir_map_arg0[") {
		t.Fatal("pure lookup copies/inserts", cpp)
	}
	get.Arguments[1] = Expression{Op: "call", Type: TypeI64, Target: "key"}
	cpp = emitCPPMap(get, []string{"input()", "key()"})
	if strings.Contains(cpp, "const auto& kir_map_arg0") || strings.Index(cpp, "input()") >= strings.Index(cpp, "key()") || needsCPPSequencing(get, map[string]bool{"key": true}) {
		t.Fatal("effectful snapshot/order", cpp)
	}
	set := Expression{Op: "map-set", Type: typ, Arguments: []Expression{input, key, key}}
	s := Statement{Op: "assign", Name: "m", Value: &set}
	bindings := map[string]string{"m": "l0"}
	if cppMapAssignmentBindings(s, Function{}, bindings)["m"] != "std::move(l0)" || bindings["m"] != "l0" {
		t.Fatal("self-set move")
	}
	del := Expression{Op: "map-delete", Type: typ, Arguments: []Expression{input, key}}
	s.Value = &del
	if cppMapAssignmentBindings(s, Function{}, bindings)["m"] != "std::move(l0)" {
		t.Fatal("self-delete move")
	}
	s.Name = "other"
	if cppMapAssignmentBindings(s, Function{}, bindings)["m"] != "l0" {
		t.Fatal("other destination moved")
	}
	s.Name = "m"
	s.Value = &set
	for _, operand := range []Expression{get, {Op: "map-len", Type: TypeI64, Arguments: []Expression{input}}, {Op: "call", Type: TypeI64, Target: "unknown"}} {
		set.Arguments[2] = operand
		if cppMapAssignmentBindings(s, Function{}, bindings)["m"] != "l0" {
			t.Fatal("old binding/effect moved")
		}
	}
	set.Arguments[2] = key
	f := Function{Parameters: []Value{{Name: "m", Type: typ, Ownership: OwnershipBorrow}}}
	if cppMapAssignmentBindings(s, f, bindings)["m"] != "l0" {
		t.Fatal("borrowed storage moved")
	}
}
