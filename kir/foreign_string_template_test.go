package kir

import (
	"bytes"
	"testing"
)

func TestForeignStringTemplateContract(t *testing.T) {
	for _, typ := range []Type{TypeString, ArrayType(0, TypeString), ArrayType(2, ArrayType(3, TypeString))} {
		for _, structured := range []bool{false, true} {
			m := foreignModule()
			f := m.Functions[1].ForeignCPP
			if structured {
				f.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: typ}}
			} else {
				f.TemplateArguments = []Type{typ}
			}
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
				t.Fatal("string template contract lost")
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !bytes.Contains(cpp, []byte("#include <string>")) || !bytes.Contains(cpp, []byte("mix<"+cppType(typ)+">")) {
				t.Fatalf("template-only string dependency: %v", err)
			}
		}
	}
	m := foreignModule()
	m.Functions[1].ForeignCPP.TemplateArguments = []Type{TypeString}
	m.Functions[1].Parameters[0].Type = TypeString
	if err := Validate(m); err == nil {
		t.Fatal("template type silently enabled string argument")
	}
	m = foreignModule()
	m.Functions[1].ForeignCPP.TemplateArguments = []Type{TypeString}
	m.Functions[1].Result = TypeString
	if err := Validate(m); err == nil {
		t.Fatal("template type silently enabled string result")
	}
}
