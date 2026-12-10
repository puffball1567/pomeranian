package kir

import "testing"

func TestOwnedArrayCallbackNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, op := range []string{"dynamic-box-transform", "dynamic-box-retain", "dynamic-box-count-if"} {
		part := ownedArrayCallbackModule(op, true)
		f, callback := part.Functions[3], part.Functions[len(part.Functions)-1]
		f.Name, f.Symbol = op, op[12:]
		if op == "dynamic-box-count-if" {
			f.Symbol = "count_if"
		}
		f.Name = f.Symbol
		callback.Name, callback.Symbol = f.Symbol+"_callback", f.Symbol+"_callback"
		f.Body[0].Value.Arguments[1].Target = callback.Symbol
		if op == "dynamic-box-retain" || op == "dynamic-box-count-if" {
			callback.Body = []Statement{ownedReturn(Expression{Op: "binary", Operator: "!=", Type: TypeBool, Arguments: []Expression{ownedVar("i", TypeI64), {Op: "constant", Type: TypeI64, Value: "1"}}})}
		}
		m.Functions = append(m.Functions, f, callback)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::int64_t n=0;n<128;++n){
 std::vector<kir_owned_scalar<std::int64_t>> items;
 if(transform(items)!=0||retain(items)!=0||count_if(items)!=0)return 1;
 items.reserve(16);const auto capacity=items.capacity();
 items.emplace_back(n);items.emplace_back(n+1);items.emplace_back(n+2);items.emplace_back(n+3);
 if(count_if(items)!=3||items.size()!=4||transform(items)!=4)return 2;
 if(retain(items)!=1||items.size()!=3||items.capacity()!=capacity)return 3;
 if(items.at(0).read()!=n||items.at(1).read()!=n+2||items.at(2).read()!=n+3)return 4;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
