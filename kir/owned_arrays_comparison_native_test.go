package kir

import (
	"fmt"
	"testing"
)

func TestOwnedArrayComparisonNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for i, op := range []string{"dynamic-box-equal", "dynamic-box-starts-with", "dynamic-box-ends-with"} {
		f := ownedArrayComparisonModule(op).Functions[3]
		f.Name, f.Symbol = fmt.Sprintf("compare_%d", i), fmt.Sprintf("compare_%d", i)
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::size_t n=0;n<=16;++n){for(std::size_t m=0;m<=17;++m){
 std::vector<kir_owned_scalar<std::int64_t>> left,right;left.reserve(n+8);right.reserve(m+8);
 std::vector<kir_scalar_ref<std::int64_t>> li,ri;
 for(std::size_t i=0;i<n;++i){left.emplace_back(static_cast<std::int64_t>(i%3));li.push_back(left.back().borrow());}
 for(std::size_t i=0;i<m;++i){right.emplace_back(static_cast<std::int64_t>(i%3));ri.push_back(right.back().borrow());}
 const auto lc=left.capacity(),rc=right.capacity();
 for(int changed=0;changed<2;++changed){
 if(changed&&m)right.at(m/2).write(9);
 bool eq=n==m,prefix=m<=n,suffix=m<=n;
 if(eq)for(std::size_t i=0;i<n;++i)eq=eq&&(left.at(i).read()==right.at(i).read());
 if(prefix)for(std::size_t i=0;i<m;++i)prefix=prefix&&(left.at(i).read()==right.at(i).read());
 if(suffix)for(std::size_t i=0;i<m;++i)suffix=suffix&&(left.at(n-m+i).read()==right.at(i).read());
 if(compare_0(left,right)!=eq||compare_1(left,right)!=prefix||compare_2(left,right)!=suffix||!compare_0(left,left)||!compare_1(left,left)||!compare_2(left,left))return 1;
 if(left.size()!=n||right.size()!=m||left.capacity()!=lc||right.capacity()!=rc)return 2;
 for(std::size_t i=0;i<n;++i)if(left.at(i).read()!=static_cast<std::int64_t>(i%3)||!left.at(i).borrow().same(li.at(i)))return 3;
 for(std::size_t i=0;i<m;++i)if(right.at(i).read()!=(changed&&i==m/2?9:static_cast<std::int64_t>(i%3))||!right.at(i).borrow().same(ri.at(i)))return 4;
 }} }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
