package kir

import (
	"fmt"
	"testing"
)

func TestOwnedArrayQueryNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for i, op := range []string{"dynamic-box-find-index", "dynamic-box-find-last-index", "dynamic-box-some", "dynamic-box-every"} {
		for j, indexed := range []bool{false, true} {
			part := ownedArrayQueryModule(op, indexed)
			f, cb := part.Functions[3], part.Functions[len(part.Functions)-1]
			f.Name, f.Symbol = fmt.Sprintf("query_%d_%d", i, j), fmt.Sprintf("query_%d_%d", i, j)
			cb.Name, cb.Symbol = f.Name+"_predicate", f.Symbol+"_predicate"
			f.Body[0].Value.Arguments[1].Target = cb.Symbol
			if indexed {
				rem := Expression{Op: "binary", Type: TypeI64, Operator: "%", Arguments: []Expression{ownedVar("i", TypeI64), {Op: "constant", Type: TypeI64, Value: "3"}}}
				cb.Body = []Statement{ownedReturn(Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{rem, {Op: "constant", Type: TypeI64, Value: "1"}}})}
			}
			m.Functions = append(m.Functions, f, cb)
		}
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::size_t n=0;n<=65;++n){
 std::vector<kir_owned_scalar<std::int64_t>> items;items.reserve(n+16);
 std::vector<kir_scalar_ref<std::int64_t>> identities;
 for(std::size_t i=0;i<n;++i){items.emplace_back(static_cast<std::int64_t>(i));identities.push_back(items.back().borrow());}
 const auto capacity=items.capacity();const auto& xs=items;
 std::int64_t first=-1,last=-1;bool all=true;
 for(std::size_t i=0;i<n;++i){if(i%3==1){if(first<0)first=static_cast<std::int64_t>(i);last=static_cast<std::int64_t>(i);}else all=false;}
 if(query_0_0(xs)!=(n?0:-1)||query_1_0(xs)!=(n?static_cast<std::int64_t>(n-1):-1)||query_2_0(xs)!=(n!=0)||!query_3_0(xs))return 1;
 if(query_0_1(xs)!=first||query_1_1(xs)!=last||query_2_1(xs)!=(first>=0)||query_3_1(xs)!=all)return 2;
 if(xs.size()!=n||xs.capacity()!=capacity)return 3;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=static_cast<std::int64_t>(i)||!xs.at(i).borrow().same(identities.at(i)))return 4;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
