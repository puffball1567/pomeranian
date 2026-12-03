package kir

import (
	"bytes"
	"testing"
)

func TestNativeScalarConversionContracts(t *testing.T) {
	for _, c := range nativeScalarConversions {
		for _, op := range []string{"method", "const-method"} {
			for _, q := range []string{"", "&", "&&"} {
				m := nativeObjectModule()
				m.Functions[1].Result = c.typ
				m.Functions[1].ForeignCPP.Symbol = c.name
				m.Functions[1].ForeignCPP.ObjectOperation = op
				m.Functions[1].ForeignCPP.ReceiverQualifier = q
				m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
				b, _, err := Encode(m)
				if err != nil {
					t.Fatal(c.name, op, q, err)
				}
				round, err := Decode(b)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(round)
				if err != nil || !bytes.Equal(b, again) {
					t.Fatal("conversion transport", err)
				}
				cpp, err := EmitCPP(round)
				if err != nil || !bytes.Contains(cpp, []byte("::"+c.name+");")) {
					t.Fatal("conversion member identity", err)
				}
				if NativeFreeOperatorSymbol(c.name) || NativeFreeOperatorSymbol("api::"+c.name) {
					t.Fatal("conversion accepted as free operator")
				}
			}
		}
	}
}

func TestNativeScalarConversionRejections(t *testing.T) {
	for _, change := range []func(*Function){
		func(f *Function) { f.Result = TypeBool },
		func(f *Function) { f.Parameters = append(f.Parameters, Value{Name: "extra", Type: TypeI64}) },
		func(f *Function) { f.ForeignCPP.TemplateArguments = []Type{TypeI64} },
		func(f *Function) {
			f.ForeignCPP.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "type", Type: TypeI64}}
		},
		func(f *Function) { f.ForeignCPP.ObjectOperation = "function" },
	} {
		m := nativeObjectModule()
		f := &m.Functions[1]
		f.ForeignCPP.Symbol = "operator std::int64_t"
		change(f)
		if Validate(m) == nil {
			t.Fatal("invalid scalar conversion accepted")
		}
	}
	for _, name := range []string{"operator int*", "operator std::uint64_t&", "operator std::uint64_t ", "operator std::uint64_t;run()", "operator long double", "operator volatile int", "operator std::vector<int>", "operator ::std::int64_t"} {
		if NativeOperatorName(name) {
			t.Fatal("unsupported conversion spelling", name)
		}
	}
}
