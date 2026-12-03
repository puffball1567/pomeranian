package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestNativeOperators(t *testing.T) {
	for _, name := range []string{"operator+", "operator-", "operator*", "operator/", "operator%", "operator&", "operator|", "operator^", "operator~", "operator!", "operator==", "operator!=", "operator<", "operator<=", "operator>", "operator>=", "operator<<", "operator>>", "operator=", "operator+=", "operator-=", "operator*=", "operator/=", "operator%=", "operator&=", "operator|=", "operator^=", "operator<<=", "operator>>=", "operator++", "operator--", "operator[]", "operator()", "operator,", "operator&&", "operator||", "operator bool"} {
		for _, qualifier := range []string{"", "&", "&&"} {
			m := nativeObjectModule()
			f := &m.Functions[1]
			f.ForeignCPP.Symbol = name
			if typ, ok := NativeScalarConversionType(name); ok {
				f.Result = typ
			}
			f.ForeignCPP.ReceiverQualifier = qualifier
			// Validate declarations independently of a caller's receiver category.
			m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
			if !NativeOperatorName(name) {
				t.Fatal(name)
			}
			raw, _, err := Encode(m)
			if err != nil {
				t.Fatal(name, err)
			}
			round, err := Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(round)
			if err != nil || !bytes.Equal(raw, again) {
				t.Fatal("operator transport", err)
			}
			cpp, err := EmitCPP(round)
			if err != nil {
				t.Fatal(name, err)
			}
			if !strings.Contains(string(cpp), "&native_fixture::Counter::"+name+");") {
				t.Fatal("operator spelling lost", name)
			}
			if round.Functions[1].Parameters[0].Ownership != nativeReceiverOwnership(f.ForeignCPP) {
				t.Fatal("operator receiver ownership", name)
			}
		}
	}
}
func TestNativeOperatorSymbolGuards(t *testing.T) {
	for _, name := range []string{"operator +", "operator bool ", "operator std::uint64_t*", "operator int*", "operator new", "operator delete", "operator<=>", "operator->", "operator()<> ", "operator+<int>", "Counter::operator+", "operator+;injected()", "operator[]/*x*/", "operator\n+", "operator\x00+"} {
		m := nativeObjectModule()
		m.Functions[1].ForeignCPP.Symbol = name
		if NativeOperatorName(name) || Validate(m) == nil {
			t.Fatalf("invalid native operator accepted %q", name)
		}
	}
	m := nativeObjectModule()
	m.Functions[1].ForeignCPP.Symbol = "operator()"
	m.Functions[1].ForeignCPP.ObjectOperation = "function"
	if Validate(m) == nil {
		t.Fatal("member operator accepted as free function")
	}
	m = nativeObjectModule()
	m.Functions[0].Result = NativeObjectType("native_counter.hpp", "native_fixture::operator+")
	if Validate(m) == nil {
		t.Fatal("operator accepted as native type")
	}
}
func TestNativeOperatorTemplate(t *testing.T) {
	m := nativeObjectModule()
	m.Functions[1].ForeignCPP.Symbol = "operator()"
	m.Functions[1].ForeignCPP.TemplateArguments = []Type{TypeI64}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cpp, []byte("::operator()<std::int64_t>")) {
		t.Fatal("operator template selection lost")
	}
}
