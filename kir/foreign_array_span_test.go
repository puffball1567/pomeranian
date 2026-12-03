package kir

import (
	"bytes"
	"testing"
)

func TestForeignArraySpanContract(t *testing.T) {
	for _, mode := range []string{"array-const-span", "array-const-span-fixed"} {
		for _, typ := range []Type{ArrayType(0, TypeString), ArrayType(2, TypeString), ArrayType(2, ArrayType(2, TypeString))} {
			m := foreignModule()
			f := &m.Functions[1]
			f.Parameters[0].Type = typ
			f.ForeignCPP.ParameterPassing = []string{mode, "value"}
			f.ForeignCPP.NoEscape = true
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
				t.Fatal("array span contract lost")
			}
			cpp, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(err)
			}
			native, view := cppForeignConstSpan(typ, "p0")
			if mode == "array-const-span-fixed" {
				native, view = cppForeignFixedConstSpan(typ, "p0")
			}
			for _, part := range []string{"#include <span>", "(*)(" + native + ", std::int8_t) noexcept", "return kir_target(" + view + ", p1);"} {
				if !bytes.Contains(cpp, []byte(part)) {
					t.Fatalf("missing %s", part)
				}
			}
			f.ForeignCPP.NoEscape = false
			if err := Validate(m); err == nil {
				t.Fatal("escaping array span accepted")
			}
		}
		m := foreignModule()
		f := &m.Functions[1]
		f.ForeignCPP.ParameterPassing = []string{mode, "value"}
		f.ForeignCPP.NoEscape = true
		if err := Validate(m); err == nil {
			t.Fatal("scalar array span accepted")
		}
	}
	m := foreignModule()
	f := &m.Functions[1]
	f.Parameters[0].Type = ArrayType(2, TypeString)
	f.ForeignCPP.ParameterPassing = []string{"const-span", "value"}
	f.ForeignCPP.NoEscape = true
	if err := Validate(m); err == nil {
		t.Fatal("legacy span silently accepted string array")
	}
}
