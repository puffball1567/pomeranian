package kir

import "testing"

func TestOwnedArrayPredicatePartitionNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	callback := FunctionType([]Type{TypeI64, TypeI64}, TypeBool)
	fallback := Function{Name: "Never", Symbol: "partition_never", Result: TypeBool, Parameters: []Value{{Name: "v", Type: TypeI64}, {Name: "i", Type: TypeI64}}, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeBool, Value: "false"})}}
	m.Functions = append(m.Functions, fallback)
	for _, op := range []string{"dynamic-box-extract-if", "dynamic-box-remove-if"} {
		f := ownedArrayPredicateModule(op, true).Functions[3]
		f.Name, f.Symbol = "Remove", "partition_remove"
		if op == "dynamic-box-extract-if" {
			f.Name, f.Symbol = "Extract", "partition_extract"
		}
		f.Parameters = append(f.Parameters, Value{Name: "cb", Type: callback})
		f.Body[0].Value.Arguments[1] = Expression{Op: "function-coalesce", Type: callback, Arguments: []Expression{ownedVar("cb", callback), {Op: "function-ref", Type: callback, Target: fallback.Symbol}}}
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
static std::uint64_t selection=0;
static std::size_t visits=0;
static bool bad_visit=false;
static std::array<std::int64_t,9> seen_values{},seen_indices{};
static bool decide(std::int64_t value,std::int64_t index) noexcept {
 if(index<0||index>=9||visits>=seen_values.size()){bad_visit=true;return false;}
 seen_values.at(visits)=value;seen_indices.at(visits)=index;++visits;
 return (selection & (std::uint64_t{1} << static_cast<unsigned>(index)))!=0;
}
int main(){for(std::size_t n=0;n<=8;++n){for(std::uint64_t bits=0;bits<(std::uint64_t{1}<<n);++bits){
 std::vector<kir_owned_scalar<std::int64_t>> xs,ys;xs.reserve(n+12);ys.reserve(n+12);std::vector<kir_scalar_ref<std::int64_t>> ids,other;
 for(std::size_t i=0;i<n;++i){xs.emplace_back(static_cast<std::int64_t>(10+i));ys.emplace_back(static_cast<std::int64_t>(10+i));ids.push_back(xs.back().borrow());other.push_back(ys.back().borrow());}
 const auto cap=xs.capacity(),otherCap=ys.capacity();selection=bits;visits=0;bad_visit=false;auto out=partition_extract(xs,decide);
 if(visits!=n||bad_visit){return 1;}
 for(std::size_t i=0;i<n;++i)if(seen_values.at(i)!=static_cast<std::int64_t>(10+i)||seen_indices.at(i)!=static_cast<std::int64_t>(i))return 2;
 std::size_t kept=0,picked=0;for(std::size_t i=0;i<n;++i){if(bits&(std::uint64_t{1}<<i)){if(picked>=out.size()||out.at(picked).read()!=static_cast<std::int64_t>(10+i)||!out.at(picked).borrow().same(ids.at(i)))return 3;++picked;}
 else{if(kept>=xs.size()||xs.at(kept).read()!=static_cast<std::int64_t>(10+i)||!xs.at(kept).borrow().same(ids.at(i)))return 4;++kept;}}
 if(xs.size()!=kept||out.size()!=picked||xs.capacity()!=cap||(picked==0&&out.capacity()!=0))return 5;
 visits=0;bad_visit=false;if(partition_remove(ys,decide)!=static_cast<std::int64_t>(picked)||visits!=n||bad_visit||ys.size()!=kept||ys.capacity()!=otherCap)return 6;
 for(std::size_t i=0;i<n;++i)if(seen_values.at(i)!=static_cast<std::int64_t>(10+i)||seen_indices.at(i)!=static_cast<std::int64_t>(i))return 7;
 kept=0;for(std::size_t i=0;i<n;++i)if(!(bits&(std::uint64_t{1}<<i))){if(ys.at(kept).read()!=static_cast<std::int64_t>(10+i)||!ys.at(kept).borrow().same(other.at(i)))return 8;++kept;}
 visits=0;auto empty=partition_extract(xs,nullptr);if(!empty.empty()||partition_remove(xs,nullptr)!=0||visits!=0||xs.size()!=kept)return 9;
}}
 std::puts("ok");
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
