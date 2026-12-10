package kir

import "testing"

func TestOwnedArrayTransferNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, item := range []struct{ op, name string }{
		{"dynamic-box-transfer", "transfer_one"}, {"dynamic-box-transfer-all", "transfer_all"}, {"dynamic-box-exchange", "exchange"},
	} {
		f := ownedArrayTransferModule(item.op).Functions[3]
		f.Name, f.Symbol = item.name, item.name
		m.Functions = append(m.Functions, f)
	}
	array := DynamicArrayType(OwnedScalarType(TypeI64))
	for _, item := range []struct {
		op, name string
		typ      Type
	}{{"dynamic-box-reserve", "reserve_signed", TypeI64}, {"dynamic-box-reserve", "reserve_unsigned", TypeU64}, {"dynamic-box-capacity", "capacity", ""}} {
		f := Function{Name: item.name, Symbol: item.name, Parameters: []Value{{Name: "xs", Type: array}}, Result: TypeI64}
		e := Expression{Op: item.op, Type: TypeI64, Arguments: []Expression{ownedVar("xs", array)}}
		if item.typ != "" {
			f.Parameters = append(f.Parameters, Value{Name: "n", Type: item.typ})
			f.Result, e.Type = TypeBool, TypeBool
			e.Arguments = append(e.Arguments, ownedVar("n", item.typ))
		}
		f.Body = []Statement{ownedReturn(e)}
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
int main(){for(std::int64_t n=0;n<128;++n){
 std::vector<kir_owned_scalar<std::int64_t>> empty_left,empty_right;
 if(!transfer_all(empty_left,empty_right)||transfer_all(empty_left,empty_left))return 9;
 if(transfer_one(empty_left,empty_right,0)||exchange(empty_left,empty_right,0,0))return 10;
 std::vector<kir_owned_scalar<std::int64_t>> d,s;
 d.emplace_back(n);d.emplace_back(n+1);
 s.emplace_back(n+2);s.emplace_back(n+3);s.emplace_back(n+4);
 if(!reserve_signed(d,16)||!reserve_signed(s,16))return 1;
 const auto dc=capacity(d),sc=capacity(s);
 if(dc<16||sc<16||reserve_signed(d,std::numeric_limits<std::int64_t>::min())||reserve_unsigned(s,std::numeric_limits<std::uint64_t>::max()))return 2;
 if(!exchange(d,s,0,2)||!transfer_one(d,s,1)||d.size()!=3||s.size()!=2)return 3;
 if(!transfer_all(d,s)||d.size()!=5||!s.empty())return 4;
 if(transfer_one(d,d,0)||transfer_all(d,d)||!exchange(d,d,0,4))return 5;
 if(d.at(0).read()!=n||d.at(1).read()!=n+1||d.at(2).read()!=n+3||d.at(3).read()!=n+2||d.at(4).read()!=n+4)return 6;
 if(transfer_one(d,s,0)||exchange(d,s,0,0)||!transfer_all(d,s))return 7;
 if(capacity(d)!=dc||capacity(s)!=sc||!reserve_unsigned(d,0))return 8;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
