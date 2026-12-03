package kir

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestIntegerMapGenericShapes(t *testing.T) {
	k, v := ParameterType("K"), ParameterType("V")
	table := MapType(k, v)
	if key, value, ok := MapInfo(table); !ok || key != k || value != v {
		t.Fatal("symbolic key framing", key, value, ok)
	}
	if validFunctionType(table, nil) || validFunctionType(table, map[string]bool{"V": true}) || !validFunctionType(table, map[string]bool{"K": true, "V": true}) {
		t.Fatal("Map hid key scope")
	}
	result := substituteType(table, map[string]Type{"K": TypeI8, "V": TypeString})
	if result != MapType(TypeI8, TypeString) {
		t.Fatal("key/value substitution", result)
	}
	packet := RecordType([]RecordField{{"value", MapType(k, DynamicArrayType(v))}})
	if !reflect.DeepEqual(recordTypeParameters(packet), []string{"K", "V"}) {
		t.Fatal("record lost Map key parameter", recordTypeParameters(packet))
	}
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "any", "comparable", "ordered", "number", "floating"} {
		want := constraint == "integer" || constraint == "signedInteger" || constraint == "unsignedInteger"
		for _, storage := range []Type{table, DynamicArrayType(table), ArrayType(0, table), RecordType([]RecordField{{"m", table}}), FunctionType([]Type{table}, table)} {
			f := Function{TypeParameters: []TypeParameter{{Name: "K", Constraint: constraint}, {Name: "V", Constraint: "comparable"}}, Parameters: []Value{{Name: "unused", Type: storage}}}
			if got := validateFunctionMapValues(f); (got == nil) != want {
				t.Fatal("key proof", constraint, storage, got)
			}
			f.Parameters = nil
			f.Body = []Statement{{Op: "block", Body: []Statement{ownedDeclare("unused", Expression{Op: "map-new", Type: table})}}}
			if got := validateFunctionMapValues(f); (got == nil) != want {
				t.Fatal("body key proof", constraint, got)
			}
			f.Body = []Statement{ownedReturn(Expression{Op: "call", Type: TypeI64, TypeArguments: []Type{storage}})}
			if got := validateFunctionMapValues(f); (got == nil) != want {
				t.Fatal("type argument key proof", constraint, got)
			}
		}
	}
	f := Function{Name: "Copy", Symbol: "copy_map", TypeParameters: []TypeParameter{{Name: "K", Constraint: "integer"}, {Name: "V", Constraint: "comparable"}}, Parameters: []Value{{Name: "v", Type: table}}, Result: table, Body: []Statement{ownedReturn(ownedVar("v", table))}}
	m := Module{Version: Version, Name: "key_generics", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}}}}
	b, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(n)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("generic key transport", err)
	}
	cpp, err := EmitCPP(n)
	if err != nil || !strings.Contains(string(cpp), "std::unordered_map<K, V>") {
		t.Fatal("generic Map emission", err)
	}
	if _, err = EmitGo(n, "maps"); err == nil {
		t.Fatal("hosted Map reached retained Go")
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("generic Map lost hosted profile")
	}
	for _, bad := range []string{"map:parameter::u64", "map:parameter:_:u64", "map:parameter:K K:u64", "map:parameter:K", "map:parameter:K::u64"} {
		if _, _, ok := MapInfo(Type(bad)); ok {
			t.Fatal("invalid key framing", bad)
		}
	}
}

func TestIntegerGenericDefaultSorting(t *testing.T) {
	p := ParameterType("K")
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "ordered", "number", "floating", "comparable", "any"} {
		context := Function{TypeParameters: []TypeParameter{{Name: "K", Constraint: constraint}}}
		want := constraint == "integer" || constraint == "signedInteger" || constraint == "unsignedInteger"
		fixed := ArrayType(2, p)
		dynamic := DynamicArrayType(p)
		for _, typ := range []Type{fixed, dynamic} {
			e := Expression{Op: "array-sorted", Type: typ, Arguments: []Expression{ownedVar("xs", typ)}}
			var err error
			if typ == dynamic {
				e.Op = "dynamic-sorted"
				err = validateDynamicCollectionForFunction(context, e)
			} else {
				err = validateArraySortForFunction(context, e)
			}
			if (err == nil) != want {
				t.Fatal("contextual total-order proof", constraint, typ, err)
			}
		}
	}
}
