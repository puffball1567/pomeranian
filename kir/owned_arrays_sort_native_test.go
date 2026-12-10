package kir

import "testing"

func TestOwnedArraySortNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, item := range []struct {
		op, name string
		indexed  bool
	}{{"dynamic-box-sort", "sort_owners", false}, {"dynamic-box-sort-by", "key_owners", true}} {
		part := ownedArraySortModule(item.op, item.indexed)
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
 std::vector<kir_owned_scalar<std::int64_t>> xs;xs.reserve(n+16);
 std::vector<kir_scalar_ref<std::int64_t>> identities;
 std::vector<std::pair<std::int64_t,std::size_t>> expected;
 for(std::size_t i=0;i<n;++i){const auto v=static_cast<std::int64_t>((i*17+n)%11);xs.emplace_back(v);identities.push_back(xs.back().borrow());expected.emplace_back(v,i);}
 const auto capacity=xs.capacity();
 std::stable_sort(expected.begin(),expected.end(),[](const auto& a,const auto& b){return a.first<b.first;});
 if(sort_owners(xs)!=static_cast<std::int64_t>(n)||xs.capacity()!=capacity)return 1;
 for(std::size_t i=0;i<n;++i){if(xs.at(i).read()!=expected.at(i).first||!xs.at(i).borrow().same(identities.at(expected.at(i).second)))return 2;}
 std::vector<std::pair<std::size_t,std::pair<std::int64_t,std::size_t>>> keyed;
 for(std::size_t i=0;i<n;++i)keyed.emplace_back(i%3,expected.at(i));
 std::stable_sort(keyed.begin(),keyed.end(),[](const auto& a,const auto& b){return a.first<b.first;});
 if(key_owners(xs)!=static_cast<std::int64_t>(n)||xs.capacity()!=capacity)return 3;
 for(std::size_t i=0;i<n;++i){if(xs.at(i).read()!=keyed.at(i).second.first||!xs.at(i).borrow().same(identities.at(keyed.at(i).second.second)))return 4;}
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
