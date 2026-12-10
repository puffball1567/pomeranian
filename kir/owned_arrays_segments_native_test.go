package kir

import "testing"

func TestOwnedArraySegmentNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, item := range []struct{ op, symbol string }{{"dynamic-box-extract-range", "segment_extract"}, {"dynamic-box-erase-range", "segment_erase"}, {"dynamic-box-rotate-at", "segment_rotate"}} {
		f := ownedArraySegmentModule(item.op, true).Functions[3]
		f.Name, f.Symbol = item.symbol, item.symbol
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
 const auto offset=[&](std::int64_t p) noexcept -> std::size_t {const auto length=static_cast<std::int64_t>(n);if(p<0)return p < -length?0:static_cast<std::size_t>(p+length);return p>=length?n:static_cast<std::size_t>(p);};
 for(const auto start:positions)for(const auto end:positions){
  std::vector<kir_owned_scalar<std::int64_t>> xs,ys;xs.reserve(n+12);ys.reserve(n+12);std::vector<kir_scalar_ref<std::int64_t>> ids,other;
  for(std::size_t i=0;i<n;++i){xs.emplace_back(static_cast<std::int64_t>(i));ys.emplace_back(static_cast<std::int64_t>(i));ids.push_back(xs.back().borrow());other.push_back(ys.back().borrow());}
  const auto cap=xs.capacity(),otherCap=ys.capacity(),first=offset(start),last=offset(end),count=first<last?last-first:0;
  auto removed=segment_extract(xs,start,end);
  if(removed.size()!=count||xs.size()!=n-count||xs.capacity()!=cap||segment_erase(ys,start,end)!=static_cast<std::int64_t>(count)||ys.size()!=n-count||ys.capacity()!=otherCap)return 1;
  for(std::size_t i=0;i<removed.size();++i)if(removed.at(i).read()!=static_cast<std::int64_t>(first+i)||!removed.at(i).borrow().same(ids.at(first+i)))return 2;
  for(std::size_t i=0;i<xs.size();++i){const auto original=i<first?i:i+count;if(xs.at(i).read()!=static_cast<std::int64_t>(original)||!xs.at(i).borrow().same(ids.at(original))||ys.at(i).read()!=static_cast<std::int64_t>(original)||!ys.at(i).borrow().same(other.at(original)))return 3;}
 }
 for(const auto pivot:positions){std::vector<kir_owned_scalar<std::int64_t>> xs;xs.reserve(n+12);std::vector<kir_scalar_ref<std::int64_t>> ids;
  for(std::size_t i=0;i<n;++i){xs.emplace_back(static_cast<std::int64_t>(i));ids.push_back(xs.back().borrow());}const auto cap=xs.capacity(),first=offset(pivot);
  if(segment_rotate(xs,pivot)!=static_cast<std::int64_t>(n)||xs.size()!=n||xs.capacity()!=cap)return 4;
  for(std::size_t i=0;i<n;++i){const auto original=(i+first)%n;if(xs.at(i).read()!=static_cast<std::int64_t>(original)||!xs.at(i).borrow().same(ids.at(original)))return 5;}
 }
}std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
