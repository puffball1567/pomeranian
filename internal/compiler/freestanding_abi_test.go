package compiler

import (
	"go/token"
	"go/types"
	"testing"
)

func TestFreestandingABIValueCoversFixedWidthIntegers(t *testing.T) {
	pkg := types.NewPackage("example.invalid/device", "device")
	tests := []struct {
		kind    types.BasicKind
		nimType string
		cType   string
		bits    uint8
		signed  bool
	}{
		{types.Bool, "bool", "uint8_t", 8, false},
		{types.Int8, "int8", "int8_t", 8, true},
		{types.Int16, "int16", "int16_t", 16, true},
		{types.Int32, "int32", "int32_t", 32, true},
		{types.Int64, "int64", "int64_t", 64, true},
		{types.Uint8, "uint8", "uint8_t", 8, false},
		{types.Uint16, "uint16", "uint16_t", 16, false},
		{types.Uint32, "uint32", "uint32_t", 32, false},
		{types.Uint64, "uint64", "uint64_t", 64, false},
	}
	for _, test := range tests {
		t.Run(test.nimType+"/"+test.cType, func(t *testing.T) {
			value, err := freestandingABIValue(pkg, types.Typ[test.kind])
			if err != nil {
				t.Fatal(err)
			}
			want := FreestandingABIValue{
				GoType: types.Typ[test.kind].Name(), NimType: test.nimType,
				CType: test.cType, Bits: test.bits, Signed: test.signed,
			}
			if value != want {
				t.Fatalf("freestanding ABI value = %+v, want %+v", value, want)
			}
		})
	}

	name := types.NewTypeName(token.NoPos, pkg, "Register", nil)
	named := types.NewNamed(name, types.Typ[types.Uint16], nil)
	value, err := freestandingABIValue(pkg, named)
	if err != nil {
		t.Fatal(err)
	}
	if value != (FreestandingABIValue{GoType: "Register", NimType: "uint16", CType: "uint16_t", Bits: 16}) {
		t.Fatalf("named freestanding ABI value = %+v", value)
	}

	for _, rejected := range []types.Type{types.Typ[types.Int], types.Typ[types.Uint], types.Typ[types.Uintptr], types.Typ[types.String]} {
		if _, err := freestandingABIValue(pkg, rejected); err == nil {
			t.Fatalf("freestanding ABI accepted %s", rejected)
		}
	}
}
