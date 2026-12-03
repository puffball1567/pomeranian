package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatingBitCastMatrix(t *testing.T) {
	count := 0
	for _, group := range [][]Type{
		{TypeI32, TypeU32, TypeF32, ArrayType(4, TypeU8)},
		{TypeI64, TypeU64, TypeF64, ArrayType(8, TypeU8)},
	} {
		for _, from := range group {
			for _, to := range group {
				e := Expression{Op: "bit-cast", Type: to, Arguments: []Expression{{Op: "variable", Name: "value", Type: from}}}
				entry := Expression{Op: "constant", Type: TypeI64, Value: "1"}
				m := Module{Version: Version, Name: "floatingBits", Entry: "entry", Functions: []Function{
					{Name: "Cast", Symbol: "cast_value", Parameters: []Value{{Name: "value", Type: from}}, Result: to, Body: []Statement{ownedReturn(e)}},
					{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(entry)}},
				}}
				data, summary, err := Encode(m)
				if err != nil {
					t.Fatal(from, to, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, other, err := Encode(decoded)
				if err != nil || summary != other || !bytes.Equal(data, again) {
					t.Fatal("bit-cast transport changed", err)
				}
				cpp, err := EmitCPP(decoded)
				if err != nil || !strings.Contains(string(cpp), "std::bit_cast<"+cppType(to)+">(p0)") {
					t.Fatal("missing exact native bit-cast", from, to, err)
				}
				if (isFloating(from) || isFloating(to)) && !strings.Contains(string(cpp), "KIR requires IEEE binary32/binary64") {
					t.Fatal("missing floating target guard", from, to)
				}
				if _, err := EmitGo(decoded, "sample"); err == nil {
					t.Fatal("retained Go unexpectedly accepted native bit-cast")
				}
				count++
			}
		}
	}
	for _, pair := range [][2]Type{{TypeF32, TypeF64}, {TypeU16, TypeF32}, {ArrayType(3, TypeU8), TypeF32}, {TypeF32, TypeBool}, {TypeF64, TypeString}, {TypeF32, ArrayType(4, TypeI8)}} {
		if validateBitCast(Expression{Op: "bit-cast", Type: pair[1], Arguments: []Expression{{Type: pair[0]}}}) == nil {
			t.Fatal("invalid floating bit-cast accepted", pair)
		}
	}
	t.Logf("%d structural native cast signatures and deterministic KIR round trips; not %d executed programs", count, count)
}

func TestFloatingLayoutTypeOnlyProfile(t *testing.T) {
	packet := RecordType([]RecordField{{Name: "a", Type: TypeF32}, {Name: "b", Type: ArrayType(2, TypeF64)}})
	for _, typ := range []Type{TypeF32, TypeF64, ArrayType(3, TypeF32), packet} {
		for _, op := range []string{"layout-size", "layout-align"} {
			e := Expression{Op: op, Type: TypeI64, TypeArguments: []Type{typ}}
			m := Module{Version: Version, Name: "layoutOnly", Entry: "entry", Functions: []Function{{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(e)}}}}
			if !moduleUsesFloating(m) {
				t.Fatal("type-only floating query bypassed target profile", typ)
			}
			out, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(out), "KIR requires IEEE binary32/binary64") {
				t.Fatal("floating layout/profile emission", typ, err)
			}
		}
	}
	e := Expression{Op: "layout-offset", Type: TypeI64, TypeArguments: []Type{packet}, Name: "b"}
	if err := validateLayoutQuery(e); err != nil {
		t.Fatal(err)
	}
}
