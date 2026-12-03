package kir

import (
	"bytes"
	"testing"
)

func TestForeignReferenceResultContract(t *testing.T) {
	for _, typ := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString, ArrayType(0, TypeU8), ArrayType(2, ArrayType(3, TypeString))} {
		m := foreignModule()
		f := &m.Functions[1]
		f.Result = typ
		f.ForeignCPP.ResultPassing = "const-ref-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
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
			t.Fatal("reference result contract lost")
		}
		cpp, err := EmitCPP(decoded)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(cpp, []byte("using kir_target_type = const "+cppType(typ)+"& (*)(")) {
			t.Fatal("missing exact const reference signature")
		}
		f.ForeignCPP.ResultLifetime = ""
		if Validate(m) == nil {
			t.Fatal("missing lifetime accepted")
		}
	}
	for _, typ := range []Type{TypeVoid, OwnedScalarType(TypeU8), FunctionType(nil, TypeU8), ArrayType(1, OwnedScalarType(TypeU8))} {
		if foreignReferenceCopyType(typ) {
			t.Fatal("unsupported reference result")
		}
	}
}
