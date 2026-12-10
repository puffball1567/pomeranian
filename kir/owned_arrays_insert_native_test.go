package kir

import "testing"

func TestOwnedArrayInsertNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, item := range []struct{ op, name string }{{"dynamic-box-push", "push_owner"}, {"dynamic-box-insert", "insert_owner"}, {"dynamic-box-transfer-range", "transfer_range"}} {
		var f Function
		if ownedArrayInsert(item.op) {
			f = ownedArrayInsertModule(item.op).Functions[3]
		} else {
			f = ownedArrayTransferModule(item.op).Functions[3]
		}
		f.Name, f.Symbol = item.name, item.name
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::int64_t n=0;n<128;++n){
 std::vector<kir_owned_scalar<std::int64_t>> d,s;
 d.reserve(16);s.reserve(16);const auto dc=d.capacity(),sc=s.capacity();
 if(!push_owner(d,kir_owned_scalar<std::int64_t>(n)))return 1;
 if(!insert_owner(d,0,kir_owned_scalar<std::int64_t>(n+1)))return 2;
 if(!insert_owner(d,2,kir_owned_scalar<std::int64_t>(n+2)))return 3;
 if(insert_owner(d,std::numeric_limits<std::uint64_t>::max(),kir_owned_scalar<std::int64_t>(n+99)))return 4;
 s.emplace_back(n+3);s.emplace_back(n+4);s.emplace_back(n+5);
 if(!transfer_range(d,s,1,2)||d.size()!=5||s.size()!=1)return 5;
 if(d.at(0).read()!=n+1||d.at(1).read()!=n||d.at(2).read()!=n+2||d.at(3).read()!=n+4||d.at(4).read()!=n+5||s.at(0).read()!=n+3)return 6;
 if(!transfer_range(d,s,1,0)||transfer_range(d,s,2,0)||transfer_range(d,d,0,0))return 7;
 if(transfer_range(d,s,std::numeric_limits<std::int64_t>::min(),0)||transfer_range(d,s,0,std::numeric_limits<std::uint64_t>::max()))return 8;
 if(d.capacity()!=dc||s.capacity()!=sc)return 9;
 std::vector<kir_owned_scalar<std::int64_t>> a,b;
 if(!transfer_range(a,b,0,0)||transfer_range(a,a,0,0))return 10;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
