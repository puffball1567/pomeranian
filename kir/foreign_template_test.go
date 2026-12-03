package kir

import (
	"bytes"
	"testing"
)

func TestForeignTemplateContract(t *testing.T) {
	m := foreignModule()
	m.Functions[1].ForeignCPP.TemplateArguments = []Type{TypeU32, TypeU64, TypeBool}
	data, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || summary != other {
		t.Fatal("template arguments lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("&::foreign_test::mix<std::uint32_t, std::uint64_t, bool>")) {
		t.Fatalf("missing typed template target: %v", err)
	}
	for _, args := range [][]Type{
		{TypeVoid}, {OwnedScalarType(TypeU32)}, {ArrayType(2, OwnedScalarType(TypeU32))}, {Type("int); injected()")},
		{TypeConstInt}, make([]Type, 17),
	} {
		bad := foreignModule()
		bad.Functions[1].ForeignCPP.TemplateArguments = args
		if err := Validate(bad); err == nil {
			t.Fatal("invalid native template arguments accepted")
		}
	}
}
