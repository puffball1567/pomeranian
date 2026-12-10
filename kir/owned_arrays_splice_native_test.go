package kir

import (
	"fmt"
	"testing"
)

func TestOwnedArraySpliceNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, n := range []int{0, 1, 2, 4} {
		f := ownedArraySpliceModule(n, false).Functions[3]
		f.Name, f.Symbol = fmt.Sprintf("splice_%d", n), fmt.Sprintf("splice_%d", n)
		m.Functions = append(m.Functions, f)
	}
	f := ownedArraySpliceModule(0, true).Functions[3]
	f.Name, f.Symbol = "splice_tail", "splice_tail"
	m.Functions = append(m.Functions, f)
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){const std::array<std::int64_t,9> positions{std::numeric_limits<std::int64_t>::min(),-12,-4,-1,0,1,3,6,std::numeric_limits<std::int64_t>::max()};
for(std::size_t n=0;n<=8;++n){const auto offset=[&](std::int64_t p) noexcept -> std::size_t {const auto length=static_cast<std::int64_t>(n);if(p<0)return p < -length?0:static_cast<std::size_t>(p+length);return p>=length?n:static_cast<std::size_t>(p);};
 for(const auto start:positions)for(const auto count:positions)for(const auto added:std::array<std::size_t,4>{0,1,2,4}){
  std::vector<kir_owned_scalar<std::int64_t>> xs;xs.reserve(n+12);std::vector<kir_scalar_ref<std::int64_t>> ids,inserted;
  for(std::size_t i=0;i<n;++i){xs.emplace_back(static_cast<std::int64_t>(i));ids.push_back(xs.back().borrow());}
  kir_owned_scalar<std::int64_t> p{100},q{101},r{102},s{103};inserted.push_back(p.borrow());inserted.push_back(q.borrow());inserted.push_back(r.borrow());inserted.push_back(s.borrow());
  const auto cap=xs.capacity(),first=offset(start);const auto removed=count<=0?std::size_t{0}:static_cast<std::size_t>(std::min(static_cast<std::uint64_t>(n-first),static_cast<std::uint64_t>(count)));
  auto result=[&](){switch(added){case 0:return splice_0(xs,start,count);case 1:return splice_1(xs,start,count,std::move(p));case 2:return splice_2(xs,start,count,std::move(p),std::move(q));default:return splice_4(xs,start,count,std::move(p),std::move(q),std::move(r),std::move(s));}}();
  if(!result.F0||result.F1.size()!=removed||xs.size()!=n-removed+added||xs.capacity()!=cap)return 1;
  for(std::size_t i=0;i<removed;++i)if(result.F1.at(i).read()!=static_cast<std::int64_t>(first+i)||!result.F1.at(i).borrow().same(ids.at(first+i)))return 2;
  for(std::size_t i=0;i<xs.size();++i){if(i<first){if(xs.at(i).read()!=static_cast<std::int64_t>(i)||!xs.at(i).borrow().same(ids.at(i)))return 3;}
   else if(i-first<added){if(xs.at(i).read()!=static_cast<std::int64_t>(100+i-first)||!xs.at(i).borrow().same(inserted.at(i-first)))return 4;}
   else{const auto old=i-added+removed;if(xs.at(i).read()!=static_cast<std::int64_t>(old)||!xs.at(i).borrow().same(ids.at(old)))return 5;}}
 }
 for(const auto start:positions){std::vector<kir_owned_scalar<std::int64_t>> xs;for(std::size_t i=0;i<n;++i)xs.emplace_back(static_cast<std::int64_t>(i));auto result=splice_tail(xs,start);const auto first=offset(start);if(!result.F0||xs.size()!=first||result.F1.size()!=n-first)return 6;for(std::size_t i=0;i<result.F1.size();++i)if(result.F1.at(i).read()!=static_cast<std::int64_t>(first+i))return 7;}
}std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
