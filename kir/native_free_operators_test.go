package kir

import (
	"bytes"
	"strings"
	"testing"
)

func nativeFreeOperatorModule(symbol, mode string, resultOwner bool) Module {
	m := nativeObjectModule()
	owner := m.Functions[0].Result
	f := &m.Functions[1]
	f.ForeignCPP.Symbol = symbol
	f.ForeignCPP.ObjectOperation = "function"
	f.ForeignCPP.ReceiverQualifier = ""
	f.ForeignCPP.ParameterPassing = []string{mode}
	if resultOwner {
		f.Result = owner
		f.ForeignCPP.ObjectOperation = "factory"
	}
	m.Functions[4].Body = []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}
	return m
}
func TestNativeFreeOperators(t *testing.T) {
	for _, name := range []string{"operator+", "operator-", "operator~", "operator!", "operator*", "operator/", "operator%", "operator&", "operator|", "operator^", "operator<<", "operator>>", "operator==", "operator!=", "operator<", "operator<=", "operator>", "operator>=", "operator+=", "operator-=", "operator*=", "operator/=", "operator%=", "operator&=", "operator|=", "operator^=", "operator<<=", "operator>>=", "operator++", "operator--", "operator,", "operator&&", "operator||"} {
		for _, prefix := range []string{"", "native_fixture::"} {
			for _, mode := range []string{"const-ref", "ref", "value", "rvalue-ref", "const-rvalue-ref"} {
				for _, owner := range []bool{false, true} {
					m := nativeFreeOperatorModule(prefix+name, mode, owner)
					raw, _, err := Encode(m)
					if err != nil {
						t.Fatal(name, mode, owner, err)
					}
					round, err := Decode(raw)
					if err != nil {
						t.Fatal(err)
					}
					again, _, err := Encode(round)
					if err != nil || !bytes.Equal(raw, again) {
						t.Fatal("free operator transport", err)
					}
					cpp, err := EmitCPP(round)
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(string(cpp), "&"+prefix+name+");") {
						t.Fatal("free operator target lost", name)
					}
					if round.Functions[1].Parameters[0].Ownership != nativeArgumentOwnership(round.Functions[1], 0) {
						t.Fatal("free operator argument mode lost")
					}
				}
			}
		}
	}
}
func TestNativeFreeOperatorGuards(t *testing.T) {
	for _, symbol := range []string{"operator=", "operator()", "operator[]", "operator bool", "native::operator=", "native::operator bool", "::operator+", "native::::operator+", "native::operator+<int>", "native::operator new", "native::operator int*", "native::operator->", "native::operator<=>", "native::operator+;run()", "native()::operator+"} {
		if NativeFreeOperatorSymbol(symbol) {
			t.Fatal("invalid free operator name", symbol)
		}
		if Validate(nativeFreeOperatorModule(symbol, "const-ref", true)) == nil {
			t.Fatal("invalid free operator accepted", symbol)
		}
	}
	m := nativeFreeOperatorModule("native_fixture::operator+", "value", true)
	m.Functions[1].Parameters[0].Type = TypeU64
	if Validate(m) == nil {
		t.Fatal("operator factory without native operands accepted")
	}
	m = nativeFreeOperatorModule("native_fixture::operator+", "const-ref", false)
	m.Functions[1].ForeignCPP.ObjectOperation = ""
	if Validate(m) == nil {
		t.Fatal("ordinary foreign signature accepted operator symbols")
	}
	m = nativeFreeOperatorModule("native_fixture::operator+", "const-ref", true)
	m.Functions[1].ForeignCPP.TemplateSpecialization = []ForeignTemplateArgument{{Kind: "constant", Type: TypeU64, Value: "64"}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cpp, []byte("&native_fixture::operator+<static_cast<std::uint64_t>(64")) {
		t.Fatal("free operator specialization lost")
	}
}
