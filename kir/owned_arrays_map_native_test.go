package kir

import "testing"

func TestOwnedArrayMapNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, item := range []struct {
		op, name string
		dynamic  bool
	}{{"dynamic-box-map", "map_copy", false}, {"dynamic-box-flat-map", "flat_fixed", false}, {"dynamic-box-flat-map", "flat_dynamic", true}} {
		part := ownedArrayMapModule(item.op, true, item.dynamic)
		f, cb := part.Functions[3], part.Functions[len(part.Functions)-1]
		f.Name, f.Symbol = item.name, item.name
		cb.Name, cb.Symbol = item.name+"_callback", item.name+"_callback"
		f.Body[0].Value.Arguments[1].Target = cb.Symbol
		m.Functions = append(m.Functions, f, cb)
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
 for(std::size_t i=0;i<n;++i){items.emplace_back(static_cast<std::int64_t>(i*3));identities.push_back(items.back().borrow());}
 const auto capacity=items.capacity();const auto& xs=items;
 auto mapped=map_copy(xs);const auto fixed=flat_fixed(xs);const auto dynamic=flat_dynamic(xs);
 if(mapped.size()!=n||fixed.size()!=2*n||dynamic!=fixed||xs.size()!=n||xs.capacity()!=capacity)return 1;
 for(std::size_t i=0;i<n;++i){if(mapped.at(i)!=static_cast<std::int64_t>(i*3)||fixed.at(2*i)!=mapped.at(i)||fixed.at(2*i+1)!=static_cast<std::int64_t>(i))return 2;}
 if(!mapped.empty())mapped.at(0)=42;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=static_cast<std::int64_t>(i*3)||!xs.at(i).borrow().same(identities.at(i)))return 3;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
