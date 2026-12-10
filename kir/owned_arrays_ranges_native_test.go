package kir

import (
	"fmt"
	"testing"
)

func TestOwnedArrayRangeNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for i, op := range []string{"dynamic-box-fill", "dynamic-box-copy-within", "dynamic-box-reverse"} {
		f := ownedArrayRangeModule(op, true).Functions[3]
		f.Name, f.Symbol = fmt.Sprintf("range_%d", i), fmt.Sprintf("range_%d", i)
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){const std::array<std::int64_t,9> positions{std::numeric_limits<std::int64_t>::min(),-12,-4,-1,0,1,3,6,std::numeric_limits<std::int64_t>::max()};
 for(std::size_t n=0;n<=8;++n){
 std::vector<kir_owned_scalar<std::int64_t>> xs;xs.reserve(n+16);std::vector<kir_scalar_ref<std::int64_t>> ids;
 for(std::size_t i=0;i<n;++i){xs.emplace_back(static_cast<std::int64_t>(i));ids.push_back(xs.back().borrow());}const auto cap=xs.capacity();
 const auto normalized=[&](std::int64_t p) noexcept -> std::size_t {const auto length=static_cast<std::int64_t>(n);if(p<0)return p < -length?0:static_cast<std::size_t>(p+length);return p>=length?n:static_cast<std::size_t>(p);};
 for(const auto start:positions)for(const auto end:positions){for(std::size_t i=0;i<n;++i)xs.at(i).write(static_cast<std::int64_t>(i));const auto first=normalized(start),last=normalized(end);const auto count=first<last?last-first:0;
 if(range_0(xs,42,start,end)!=static_cast<std::int64_t>(count))return 1;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=(i>=first&&i<last?42:static_cast<std::int64_t>(i))||!xs.at(i).borrow().same(ids.at(i)))return 2;
 }
 for(const auto target:positions)for(const auto start:positions)for(const auto end:positions){
 std::vector<std::int64_t> original;for(std::size_t i=0;i<n;++i){xs.at(i).write(static_cast<std::int64_t>(i));original.push_back(static_cast<std::int64_t>(i));}
 auto expected=original;const auto to=normalized(target),first=normalized(start),last=normalized(end);const auto count=std::min(first<last?last-first:0,n-to);
 for(std::size_t i=0;i<count;++i)expected.at(to+i)=original.at(first+i);
 if(range_1(xs,target,start,end)!=static_cast<std::int64_t>(count))return 3;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=expected.at(i)||!xs.at(i).borrow().same(ids.at(i)))return 4;
 }
 if(range_2(xs)!=static_cast<std::int64_t>(n))return 5;
 for(std::size_t i=0;i<n;++i)if(!xs.at(i).borrow().same(ids.at(n-i-1)))return 6;
 if(range_2(xs)!=static_cast<std::int64_t>(n)||xs.size()!=n||xs.capacity()!=cap)return 7;
 for(std::size_t i=0;i<n;++i)if(!xs.at(i).borrow().same(ids.at(i)))return 8;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
