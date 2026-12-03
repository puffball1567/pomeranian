package compiler

import (
	"bytes"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestFreestandingIRTypeIDIsExactAndProductNeutral(t *testing.T) {
	pkg := types.NewPackage("example.invalid/lowlevel", "lowlevel")
	word := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Word", nil), types.Typ[types.Uint32], nil)
	pair := types.NewNamed(
		types.NewTypeName(token.NoPos, pkg, "Pair", nil),
		types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, pkg, "Low", word, false),
			types.NewField(token.NoPos, pkg, "High", word, false),
		}, nil),
		nil,
	)
	tests := []struct {
		typ  types.Type
		want string
	}{
		{nil, "none"},
		{types.Typ[types.Bool], "bool"},
		{types.Typ[types.Int8], "i8"},
		{types.Typ[types.Int16], "i16"},
		{types.Typ[types.Int32], "i32"},
		{types.Typ[types.Int64], "i64"},
		{types.Typ[types.Uint8], "u8"},
		{types.Typ[types.Uint16], "u16"},
		{types.Typ[types.Uint32], "u32"},
		{types.Typ[types.Uint64], "u64"},
		{types.NewArray(word, 4), "array:4<named:Word<u32>>"},
		{pair, "named:Pair<struct:{Low:named:Word<u32>;High:named:Word<u32>}>"},
	}
	for _, test := range tests {
		if got := freestandingIRTypeID(pkg, test.typ); got != test.want {
			t.Errorf("freestandingIRTypeID(%v) = %q, want %q", test.typ, got, test.want)
		}
	}
}

func TestEncodeFreestandingIRIsDeterministic(t *testing.T) {
	module := FreestandingIRModule{
		Version: freestandingIRVersion,
		Package: "lowlevel",
		Types: []FreestandingIRType{
			{Name: "Word", Representation: "named:Word<u32>"},
		},
		Functions: []FreestandingIRFunction{
			{
				GoName: "Result", Symbol: "g526573756c74", Parameters: []FreestandingIRValue{},
				Results:    []FreestandingIRValue{{Type: "named:Word<u32>"}},
				Operations: []FreestandingIROperation{{Code: "return", Type: "named:Word<u32>"}},
			},
		},
		EntrySymbol: "g526573756c74",
	}
	first, firstSummary, err := encodeFreestandingIR(module)
	if err != nil {
		t.Fatal(err)
	}
	second, secondSummary, err := encodeFreestandingIR(module)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) || firstSummary != secondSummary {
		t.Fatal("freestanding IR encoding is not deterministic")
	}
	if !bytes.HasSuffix(first, []byte("\n")) || firstSummary.Version != freestandingIRVersion ||
		firstSummary.TypeCount != 1 || firstSummary.FunctionCount != 1 || firstSummary.OperationCount != 1 ||
		firstSummary.EntrySymbol != module.EntrySymbol || !strings.HasPrefix(firstSummary.Digest, "sha256:") {
		t.Fatalf("freestanding IR summary = %#v", firstSummary)
	}
}
