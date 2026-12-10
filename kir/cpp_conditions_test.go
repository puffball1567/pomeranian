package kir

import "testing"

func TestCPPControlConditionsNative(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	one := Expression{Op: "constant", Type: TypeI64, Value: "1"}
	p, n := ownedVar("p", owner), ownedVar("n", TypeI64)
	condition := effectBinary("==", TypeBool, n, Expression{Op: "constant", Type: TypeI64, Value: "3"})
	selected := selectValue(condition, ownedRead(p), zero)
	x, y := ownedVar("x", TypeF64), ownedVar("y", TypeF64)
	floatCondition := effectBinary("==", TypeBool, x, y)
	loopCondition := effectBinary("==", TypeBool, n, zero)
	m := Module{Version: Version, Name: "control_conditions", Memory: MemoryHosted, Entry: "entry", Functions: []Function{
		{Name: "Choose", Symbol: "choose", Parameters: []Value{{Name: "p", Type: owner}, {Name: "n", Type: TypeI64}}, Result: TypeI64, Body: []Statement{ownedReturn(selected)}},
		{Name: "FloatEqual", Symbol: "float_equal", Parameters: []Value{{Name: "x", Type: TypeF64}, {Name: "y", Type: TypeF64}}, Result: TypeI64, Body: []Statement{{Op: "if", Condition: &floatCondition, Then: []Statement{ownedReturn(one)}, Else: []Statement{ownedReturn(zero)}}}},
		{Name: "Loop", Symbol: "loop", Parameters: []Value{{Name: "n", Type: TypeI64}}, Result: TypeI64, Body: []Statement{{Op: "while", Condition: &loopCondition, Body: []Statement{{Op: "assign", Name: "n", Type: TypeI64, Value: &one}}}, ownedReturn(n)}},
		{Name: "Entry", Symbol: "entry", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(zero)}},
	}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::int64_t n=0;n<128;++n){
 kir_owned_scalar<std::int64_t> owner(n);
 if(choose(owner,3)!=n||choose(owner,2)!=0)return 1;
 if(float_equal(0.0,-0.0)!=1||float_equal(2.0,3.0)!=0)return 2;
 const auto nan=std::numeric_limits<double>::quiet_NaN();
 if(float_equal(nan,nan)!=0||loop(0)!=1||loop(4)!=4)return 3;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
