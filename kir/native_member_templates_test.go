package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeMemberTemplates(t *testing.T) {
	for _, operation := range []string{"method", "const-method"} {
		for _, qualifier := range []string{"", "&", "&&"} {
			for _, structured := range []bool{false, true} {
				m := nativeObjectModule()
				f := &m.Functions[1]
				f.ForeignCPP.ObjectOperation = operation
				f.ForeignCPP.ReceiverQualifier = qualifier
				if structured {
					f.ForeignCPP.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: TypeI64}, {Kind: "constant", Type: TypeU64, Value: "18446744073709551615"}, {Kind: "constant", Type: TypeI64, Value: "-9223372036854775808"}, {Kind: "constant", Type: TypeBool, Value: "true"}}
				} else {
					f.ForeignCPP.TemplateArguments = []Type{TypeI64}
				}
				// This matrix validates declarations independently of a caller's borrow.
				m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
				raw, _, err := Encode(m)
				if err != nil {
					t.Fatal(err)
				}
				round, err := Decode(raw)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(round)
				if err != nil || !bytes.Equal(raw, again) {
					t.Fatal("member template transport", err)
				}
				got, err := EmitCPP(round)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(got), "&native_fixture::Counter::read<std::int64_t") {
					t.Fatal("member specialization omitted")
				}
				if structured && (!bytes.Contains(got, []byte("static_cast<std::uint64_t>(18446744073709551615ULL)")) || !bytes.Contains(got, []byte("static_cast<bool>(true)"))) {
					t.Fatal("typed member constants lost")
				}
				if round.Functions[1].Parameters[0].Ownership != nativeReceiverOwnership(f.ForeignCPP) {
					t.Fatal("template receiver ownership")
				}
			}
		}
	}
}
func TestNativeMemberTemplateGuards(t *testing.T) {
	for _, change := range []func(*ForeignCPP){
		func(f *ForeignCPP) { f.TemplateArguments = []Type{TypeVoid} },
		func(f *ForeignCPP) { f.TemplateArguments = make([]Type, 17) },
		func(f *ForeignCPP) {
			f.TemplateArguments = []Type{TypeI64}
			f.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: TypeI64}}
		},
		func(f *ForeignCPP) {
			f.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "constant", Type: TypeU8, Value: "256"}}
		},
		func(f *ForeignCPP) {
			f.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "constant", Type: TypeBool, Value: "1"}}
		},
		func(f *ForeignCPP) {
			f.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: TypeI64, Value: "x"}}
		},
		func(f *ForeignCPP) { f.Symbol = "read<int>"; f.TemplateArguments = []Type{TypeI64} },
	} {
		m := nativeObjectModule()
		change(m.Functions[1].ForeignCPP)
		if err := Validate(m); err == nil {
			t.Fatal("invalid member specialization accepted")
		}
	}
	m := nativeObjectModule()
	m.Functions[0].ForeignCPP.TemplateArguments = []Type{TypeI64}
	if err := Validate(m); err == nil {
		t.Fatal("constructor template selector accepted")
	}
}
func TestNativeMemberTemplateValueTypeHeaders(t *testing.T) {
	m := nativeObjectModule()
	f := &m.Functions[1]
	f.ForeignCPP.TemplateArguments = []Type{TypeString, ArrayType(2, TypeString)}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"#include <string>", "#include <array>", "::read<std::string, std::array<std::string, 2>>"} {
		if !bytes.Contains(cpp, []byte(want)) {
			t.Fatal("missing member template type support", want)
		}
	}
}
