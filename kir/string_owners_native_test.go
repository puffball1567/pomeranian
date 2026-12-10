package kir

import "testing"

func TestStringOwnerNativeSafety(t *testing.T) {
	cpp, err := EmitCPP(stringOwnerModule())
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(int n=0;n<128;++n){
 const auto initial=std::string("\0\xff",2)+std::string(96,'a');
 const auto replacement=std::string("\0\xc0\xaf",3)+std::string(128,'b');
 kir_owned_scalar<std::string> p(initial);
 const auto before=peek(p);std::string observed;
 {const auto r=p.borrow();if(!r.has())return 1;observed=r.value();}
 p.write(replacement);
 if(before!=initial||observed!=initial||peek(p)!=replacement)return 2;
 const auto transferred=give(std::move(p));
 const auto released=drain(give(kir_owned_scalar<std::string>(replacement)));
 if(peek(transferred)!=replacement||released!=replacement)return 3;
 const kir_scalar_ref<std::string> absent;
 if(absent.has()||!absent.value().empty())return 4;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
