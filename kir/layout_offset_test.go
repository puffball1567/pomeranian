package kir

import (
	"strings"
	"testing"
)

func TestFixedArrayLayoutOffset(t *testing.T) {
	const sample = Type(`native-struct:Sample:align=16,0,0:[{"name":"tag","type":"u8"},{"name":"words","type":"array:2:u16"}]`)
	grid := ArrayType(2, ArrayType(3, sample))
	matrix := ArrayType(2, ArrayType(3, TypeU32))
	envelope := RecordType([]RecordField{{Name: "head", Type: TypeU8}, {Name: "samples", Type: matrix}})
	for _, tc := range []struct {
		typ    Type
		path   string
		wanted []string
	}{
		{grid, "[1]", []string{"sizeof(kir_layout_element) * 1ULL", "std::array<" + cppNativeStructName(sample) + ", 3>"}},
		{grid, "[1][2].words[1]", []string{"offsetOf requires a fixed array", "sizeof(kir_layout_element) * 2ULL", "offsetof(kir_layout_type, words[1])"}},
		{envelope, "samples[1][2]", []string{"offsetof(kir_layout_type, F1)", "sizeof(kir_layout_element) * 2ULL"}},
	} {
		e := Expression{Op: "layout-offset", Type: TypeI64, Name: tc.path, TypeArguments: []Type{tc.typ}}
		m := Module{Version: Version, Name: "offset", Entry: "offset", Functions: []Function{{
			Name: "offset", Symbol: "offset", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(e)},
		}}}
		out, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		for _, expected := range tc.wanted {
			if !strings.Contains(string(out), expected) {
				t.Errorf("%s: generated code is missing %q", tc.path, expected)
			}
		}
	}
	for _, tc := range []struct {
		typ  Type
		path string
	}{
		{grid, ""}, {grid, "[2]"}, {grid, "[1][3]"}, {grid, "[1].[0]"}, {grid, "[1]x"},
		{grid, "[1][02]"}, {grid, "[-1]"}, {grid, "[1][2].words[2]"},
		{ArrayType(0, TypeU16), "[0]"}, {TypeU32, "[0]"}, {envelope, "head[0]"},
	} {
		if validateLayoutQuery(Expression{Op: "layout-offset", Type: TypeI64, Name: tc.path, TypeArguments: []Type{tc.typ}}) == nil {
			t.Errorf("accepted invalid offset %s in %s", tc.path, tc.typ)
		}
	}
}
