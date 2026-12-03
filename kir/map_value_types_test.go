package kir

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestMapValueShapes(t *testing.T) {
	keys := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString}
	values := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64, TypeString, ArrayType(2, TypeString), DynamicArrayType(TypeString), RecordType([]RecordField{{"items", DynamicArrayType(TypeString)}, {"pair", ArrayType(2, TypeF64)}}), FunctionType([]Type{TypeI64}, TypeI64), ArrayType(0, DynamicArrayType(TypeString))}
	for _, key := range keys {
		for _, value := range values {
			typ := MapType(key, value)
			if k, v, ok := MapInfo(typ); !ok || k != key || v != value {
				t.Fatal("map shape", typ)
			}
			input := ownedVar("input", typ)
			get := Expression{Op: "map-get", Type: mapGetResult(value), Arguments: []Expression{input, ownedVar("key", key)}}
			f := Function{Name: "Get", Symbol: "get_value", Parameters: []Value{{Name: "input", Type: typ}, {Name: "key", Type: key}}, Result: get.Type, Body: []Statement{ownedReturn(get)}}
			zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
			m := Module{Version: Version, Name: "map_values", Memory: MemoryHosted, Entry: "result", Functions: []Function{f, {Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(zero)}}}}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(key, value, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("map transport", err)
			}
			if _, err := EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
			for _, op := range []Expression{{Op: "map-values", Type: DynamicArrayType(value), Arguments: []Expression{input}}, {Op: "map-entries", Type: DynamicArrayType(mapEntryType(key, value)), Arguments: []Expression{input}}} {
				if err := validateMap(op); err != nil {
					t.Fatal(op.Op, key, value, err)
				}
			}
			decoded.Memory = ""
			if Validate(decoded) == nil {
				t.Fatal("empty/dead map signature bypassed allocation profile")
			}
		}
	}
	for _, value := range []Type{OwnedScalarType(TypeI64), ChannelType(TypeI64), ScalarRefType(TypeI64), MapType(TypeString, OwnedScalarType(TypeI64)), ArrayType(0, MapType(TypeString, OwnedScalarType(TypeI64))), RecordType([]RecordField{{"owner", OwnedScalarType(TypeI64)}}), FunctionType([]Type{ChannelType(TypeI64)}, TypeI64)} {
		if _, _, ok := MapInfo(MapType(TypeString, value)); ok {
			t.Fatal("capability map value accepted", value)
		}
	}
}
func TestMapValueGenericProof(t *testing.T) {
	p := ParameterType("T")
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "number", "floating"} {
		for _, value := range []Type{p, ArrayType(0, p), DynamicArrayType(p), RecordType([]RecordField{{"items", DynamicArrayType(p)}}), FunctionType([]Type{p}, p)} {
			typ := MapType(TypeString, value)
			f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Parameters: []Value{{Name: "unused", Type: typ}}}
			if err := validateFunctionMapValues(f); (err == nil) != (bound != "any") {
				t.Fatal(bound, value, err)
			}
			f.Parameters = nil
			f.Body = []Statement{{Op: "block", Body: []Statement{ownedDeclare("unused", Expression{Op: "map-new", Type: typ})}}}
			if err := validateFunctionMapValues(f); (err == nil) != (bound != "any") {
				t.Fatal("body proof", bound, value, err)
			}
			f.Body = []Statement{ownedReturn(Expression{Op: "call", Type: TypeI64, TypeArguments: []Type{typ}})}
			if err := validateFunctionMapValues(f); (err == nil) != (bound != "any") {
				t.Fatal("type argument proof", bound, value, err)
			}
		}
	}
	typ := MapType(TypeString, RecordType([]RecordField{{"value", p}}))
	if validFunctionType(typ, nil) || !validFunctionType(typ, map[string]bool{"T": true}) {
		t.Fatal("Map hid undeclared type parameter")
	}
	specialized := substituteType(typ, map[string]Type{"T": TypeString})
	if specialized != MapType(TypeString, RecordType([]RecordField{{"value", TypeString}})) {
		t.Fatal("map specialization", specialized)
	}
	if !reflect.DeepEqual(recordTypeParameters(mapGetResult(typ)), []string{"T"}) {
		t.Fatal("Map hidden in generic record was not discovered")
	}
}
func TestMapValueDependencyDiscovery(t *testing.T) {
	inner := RecordType([]RecordField{{"words", ArrayType(2, TypeString)}, {"fn", FunctionType([]Type{TypeF32}, TypeF64)}})
	value := RecordType([]RecordField{{"rows", DynamicArrayType(inner)}})
	table := MapType(TypeI64, value)
	f := Function{Name: "Unused", Symbol: "unused", Parameters: []Value{{Name: "table", Type: table}}, Result: TypeVoid}
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	m := Module{Version: Version, Memory: MemoryHosted, Name: "dependencies", Entry: "result", Functions: []Function{f, {Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(zero)}}}}
	if !moduleUsesArrays(m) || !moduleUsesDynamicArrays(m) || !moduleUsesStrings(m) || !moduleUsesFloating(m) {
		t.Fatal("Map signature hid a native type dependency")
	}
	records := moduleRecordTypes(m)
	if !reflect.DeepEqual(records, []Type{inner, value}) {
		t.Fatal("record dependency order", records)
	}
	code, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "std::vector<") || !strings.Contains(string(code), cppRecordBaseName(inner)) {
		t.Fatal("map dependency emission", err)
	}
}
