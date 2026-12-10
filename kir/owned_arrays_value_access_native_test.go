package kir

import (
	"fmt"
	"testing"
)

func TestOwnedArrayValueAccessNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for i, op := range []string{"dynamic-box-index-of", "dynamic-box-last-index-of", "dynamic-box-includes"} {
		for j, start := range []bool{false, true} {
			f := ownedArrayValueAccessModule(op, start, TypeI64).Functions[3]
			f.Name, f.Symbol = fmt.Sprintf("search_%d_%d", i, j), fmt.Sprintf("search_%d_%d", i, j)
			m.Functions = append(m.Functions, f)
		}
	}
	for i, index := range []Type{TypeI8, TypeU8, TypeI64, TypeU64} {
		f := ownedArrayValueAccessModule("dynamic-box-at", false, index).Functions[3]
		f.Name, f.Symbol = fmt.Sprintf("at_%d", i), fmt.Sprintf("at_%d", i)
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::size_t n=0;n<=65;++n){
 std::vector<kir_owned_scalar<std::int64_t>> items;items.reserve(n+16);std::vector<kir_scalar_ref<std::int64_t>> identities;
 for(std::size_t i=0;i<n;++i){items.emplace_back(static_cast<std::int64_t>(i%3));identities.push_back(items.back().borrow());}
 const auto cap=items.capacity();const auto& xs=items;const auto length=static_cast<std::int64_t>(n);
 for(std::int64_t needle=-1;needle<=3;++needle){
 std::int64_t first=-1,last=-1;for(std::size_t i=0;i<n;++i)if(static_cast<std::int64_t>(i%3)==needle){if(first<0)first=static_cast<std::int64_t>(i);last=static_cast<std::int64_t>(i);}
 if(search_0_0(xs,needle)!=first||search_1_0(xs,needle)!=last||search_2_0(xs,needle)!=(first>=0))return 1;
 for(const auto p:{std::numeric_limits<std::int64_t>::min(),std::int64_t{-66},std::int64_t{-5},std::int64_t{-1},std::int64_t{0},std::int64_t{1},std::int64_t{64},std::int64_t{65},std::int64_t{66},std::numeric_limits<std::int64_t>::max()}){
 auto start=p;if(start<0)start=start < -length?0:start+length;first=-1;for(auto i=start;i<length;++i)if(i%3==needle){first=i;break;}
 auto end=p;if(end<0)end=end < -length?-1:end+length;if(end>=length)end=length-1;last=-1;for(auto i=end;i>=0;--i)if(i%3==needle){last=i;break;}
 if(search_0_1(xs,needle,p)!=first||search_1_1(xs,needle,p)!=last||search_2_1(xs,needle,p)!=(first>=0))return 2;
 }}
 for(const auto p:{std::numeric_limits<std::int64_t>::min(),std::int64_t{-66},std::int64_t{-5},std::int64_t{-1},std::int64_t{0},std::int64_t{1},std::int64_t{65},std::numeric_limits<std::int64_t>::max()}){
 const auto r=at_2(xs,p);const auto pos=p<0?(p < -length?-1:p+length):p;const bool ok=pos>=0&&pos<length;
 if(r.F0!=ok||r.F1!=(ok?pos%3:0))return 3;
 }
 if(at_0(xs,std::numeric_limits<std::int8_t>::min()).F0||at_1(xs,std::numeric_limits<std::uint8_t>::max()).F0||at_3(xs,std::numeric_limits<std::uint64_t>::max()).F0)return 4;
 const auto last=at_0(xs,std::int8_t{-1});if(last.F0!=(n!=0)||last.F1!=(n?(length-1)%3:0))return 5;
 if(xs.size()!=n||xs.capacity()!=cap)return 6;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=static_cast<std::int64_t>(i%3)||!xs.at(i).borrow().same(identities.at(i)))return 7;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
