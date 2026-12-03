package kir

import (
	"bytes"
	"testing"
)

func TestNativeReferenceResultContracts(t *testing.T) {
	for _, mode := range []string{"const-ref-copy", "ref-copy", "receiver-ref-discard", "receiver-const-ref-discard", "rvalue-ref-copy", "const-rvalue-ref-copy", "receiver-rvalue-ref-discard", "receiver-const-rvalue-ref-discard"} {
		for _, op := range []string{"method", "const-method"} {
			for _, q := range []string{"", "&", "&&"} {
				m := nativeObjectModule()
				f := &m.Functions[1]
				f.ForeignCPP.ObjectOperation = op
				f.ForeignCPP.ReceiverQualifier = q
				f.ForeignCPP.ResultPassing = mode
				f.ForeignCPP.ResultLifetime, _ = NativeReferenceResultLifetime(mode)
				projection, _ := NativeReferenceResultProjection(mode)
				if projection.Discard {
					f.Result = TypeVoid
				}
				m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
				b, _, err := Encode(m)
				if err != nil {
					t.Fatal(mode, op, q, err)
				}
				round, err := Decode(b)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(round)
				if err != nil || !bytes.Equal(b, again) {
					t.Fatal("reference projection transport", err)
				}
				cpp, err := EmitCPP(round)
				if err != nil {
					t.Fatal(err)
				}
				want := cppNativeReferenceResult(round.Functions[1], "unused") + " (native_fixture::Counter::*)()"
				if !bytes.Contains(cpp, []byte(want)) {
					t.Fatal("native reference signature lost", want)
				}
			}
		}
	}
}

func TestNativeReferenceResultRejections(t *testing.T) {
	for _, change := range []func(*Function){
		func(f *Function) { f.ForeignCPP.ResultLifetime = "" },
		func(f *Function) { f.ForeignCPP.ResultLifetime = "receiver" },
		func(f *Function) { f.ForeignCPP.ResultPassing = "ref" },
		func(f *Function) { f.ForeignCPP.ObjectOperation = "factory" },
		func(f *Function) { f.Result = f.Parameters[0].Type },
		func(f *Function) { f.Result = ArrayType(4097, TypeString) },
		func(f *Function) { f.Result = TypeVoid },
		func(f *Function) { f.ForeignCPP.Symbol = "operator std::int64_t" },
		func(f *Function) { f.ForeignCPP.NoEscape = false },
	} {
		m := nativeObjectModule()
		f := &m.Functions[1]
		f.ForeignCPP.ResultPassing = "const-ref-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
		change(f)
		if Validate(m) == nil {
			t.Fatal("invalid native reference projection accepted")
		}
	}
	m := nativeObjectModule()
	m.Functions[1].ForeignCPP.ResultPassing = "receiver-ref-discard"
	m.Functions[1].ForeignCPP.ResultLifetime = "until-discard"
	if Validate(m) == nil {
		t.Fatal("nonvoid discarded reference accepted")
	}
}
