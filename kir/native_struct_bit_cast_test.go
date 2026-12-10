package kir

import (
	"strings"
	"testing"
)

func TestNativeStructBitCast(t *testing.T) {
	const mark = Type(`native-struct:Mark:[{"name":"coords","type":"array:2:i16"},{"name":"id","type":"u32"}]`)
	const snapshot = Type(`native-struct:Snapshot:[{"name":"key","type":"native-struct:Mark:[{\"name\":\"coords\",\"type\":\"array:2:i16\"},{\"name\":\"id\",\"type\":\"u32\"}]"},{"name":"lanes","type":"array:12:u8"}]`)
	const words = Type(`native-struct:Words:align=4,0:[{"name":"words","type":"array:5:u32"}]`)
	const boolean = Type(`native-struct:Flags:[{"name":"active","type":"bool"}]`)
	const floating = Type(`native-struct:Reading:[{"name":"sample","type":"f32"}]`)
	const empty = Type(`native-struct:Empty:[]`)
	bytes := ArrayType(20, TypeU8)
	wordsArray := ArrayType(5, TypeU32)
	keys := ArrayType(2, mark)
	shorts := ArrayType(4, ArrayType(2, TypeI16))
	for _, tc := range []struct {
		from, to Type
		valid    bool
	}{
		{snapshot, bytes, true}, {bytes, snapshot, true}, {snapshot, words, true},
		{mark, TypeU64, true}, {TypeU64, mark, true},
		{snapshot, wordsArray, true}, {wordsArray, snapshot, true},
		{keys, shorts, true}, {shorts, keys, true},
		{ArrayType(2, TypeU16), TypeI32, true}, {TypeU64, ArrayType(2, TypeI32), true},
		{snapshot, ArrayType(4, TypeU8), false}, {wordsArray, shorts, false},
		{ArrayType(0, TypeU32), ArrayType(0, TypeU8), false},
		{ArrayType(1, TypeBool), TypeU8, false}, {ArrayType(1, TypeF32), TypeU32, false},
		{TypeU8, boolean, false}, {floating, TypeU32, false}, {TypeU8, empty, false},
		{mark, TypeF64, false},
	} {
		value := Expression{Op: "bit-cast", Type: tc.to, Arguments: []Expression{{Op: "variable", Type: tc.from}}}
		if err := validateBitCast(value); (err == nil) != tc.valid {
			t.Errorf("%s -> %s: %v", tc.from, tc.to, err)
		}
	}
	e := Expression{Op: "bit-cast", Type: snapshot, Arguments: []Expression{{Op: "variable", Name: "input", Type: bytes}}}
	m := Module{Version: Version, Name: "cast", Entry: "result", Functions: []Function{{
		Name: "Cast", Symbol: "cast", Result: snapshot, Parameters: []Value{{Name: "input", Type: bytes}},
		Body: []Statement{{Op: "return", Value: &e}},
	}, {
		Name: "Result", Symbol: "result", Result: TypeU64, ExportC: true,
		Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeU64, Value: "0"})},
	}}}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	emitted := string(code)
	for _, expected := range []string{
		"struct " + cppNativeStructName(snapshot),
		"sizeof(" + cppNativeStructName(snapshot) + ") == 20ULL",
		"std::has_unique_object_representations_v<" + cppNativeStructName(snapshot) + ">",
		"std::bit_cast<" + cppNativeStructName(snapshot) + ">(p0)",
	} {
		if !strings.Contains(emitted, expected) {
			t.Errorf("missing %q in generated C++", expected)
		}
	}
}
