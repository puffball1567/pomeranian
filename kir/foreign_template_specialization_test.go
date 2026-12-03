package kir

import (
	"bytes"
	"testing"
)

func TestForeignTemplateSpecialization(t *testing.T) {
	m := foreignModule()
	f := m.Functions[1].ForeignCPP
	f.TemplateSpecialization = []ForeignTemplateArgument{
		{Kind: "type", Type: TypeU64},
		{Kind: "constant", Type: TypeU64, Value: "18446744073709551615"},
		{Kind: "constant", Type: TypeI64, Value: "-9223372036854775808"},
		{Kind: "constant", Type: TypeBool, Value: "false"},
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
		t.Fatal("specialization lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"static_cast<std::uint64_t>(18446744073709551615ULL)", "static_cast<std::int64_t>((-9223372036854775807LL - 1LL))", "static_cast<bool>(false)"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, arg := range []ForeignTemplateArgument{
		{Kind: "constant", Type: TypeU8, Value: "256"}, {Kind: "constant", Type: TypeI8, Value: "-129"},
		{Kind: "constant", Type: TypeU64, Value: "-1"}, {Kind: "constant", Type: TypeU64, Value: "18446744073709551616"},
		{Kind: "constant", Type: TypeI64, Value: "9223372036854775808"},
		{Kind: "constant", Type: TypeU32, Value: "01"}, {Kind: "constant", Type: TypeI32, Value: "+1"},
		{Kind: "constant", Type: TypeU32, Value: "1);bad()"}, {Kind: "constant", Type: TypeU32},
		{Kind: "constant", Type: TypeBool, Value: "1"}, {Kind: "type", Type: TypeU32, Value: "2"},
		{Kind: "constant", Type: TypeString, Value: "hello"}, {Kind: "expression", Type: TypeU32, Value: "1"},
	} {
		bad := foreignModule()
		bad.Functions[1].ForeignCPP.TemplateSpecialization = []ForeignTemplateArgument{arg}
		if err := Validate(bad); err == nil {
			t.Fatalf("invalid argument accepted: %+v", arg)
		}
	}
	f.TemplateArguments = []Type{TypeU32}
	if err := Validate(m); err == nil {
		t.Fatal("ambiguous argument lists accepted")
	}
	f.TemplateArguments = nil
	f.TemplateSpecialization = make([]ForeignTemplateArgument, 17)
	if err := Validate(m); err == nil {
		t.Fatal("oversized list accepted")
	}
}
