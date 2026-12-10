package kir

import (
	"fmt"
	"strings"
	"testing"
)

func TestOwnedArrayFindNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for i, op := range []string{"dynamic-box-find", "dynamic-box-find-last", "dynamic-box-find-or", "dynamic-box-find-last-or"} {
		part := ownedArrayFindModule(op, true)
		f, cb := part.Functions[3], part.Functions[len(part.Functions)-1]
		f.Name, f.Symbol = fmt.Sprintf("find_%d", i), fmt.Sprintf("find_%d", i)
		cb.Name, cb.Symbol = f.Name+"_predicate", f.Symbol+"_predicate"
		f.Body[0].Value.Arguments[1].Target = cb.Symbol
		rem := Expression{Op: "binary", Type: TypeI64, Operator: "%", Arguments: []Expression{ownedVar("i", TypeI64), {Op: "constant", Type: TypeI64, Value: "3"}}}
		cb.Body = []Statement{ownedReturn(Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{rem, {Op: "constant", Type: TypeI64, Value: "1"}}})}
		m.Functions = append(m.Functions, f, cb)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var stageCalls []string
	for _, op := range []string{"dynamic-box-find-or", "dynamic-box-find-last-or"} {
		e := *ownedArrayFindModule(op, true).Functions[3].Body[0].Value
		e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "1"})
		e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeI64, TypeI64}, TypeBool)
		if err := validateOwnedArrayAccess(e); err != nil {
			t.Fatal(err)
		}
		stageCalls = append(stageCalls, emitCPPOwnedArrayFind(e, []string{"StageInput(xs)", "StageFactory()", "StageFallback()", "StageCapture()"}))
	}
	harness := `
#include <cstdio>
static int stage=0,calls=0;static std::uint64_t trace=0;static bool bad=false,match=false;
static const std::vector<kir_owned_scalar<std::int64_t>>& StageInput(const std::vector<kir_owned_scalar<std::int64_t>>& xs) noexcept {stage=stage*10+1;return xs;}
static bool StagePredicate(std::int64_t capture,std::int64_t v,std::int64_t i) noexcept {++calls;trace=trace*131+static_cast<std::uint64_t>(i+1);if(stage!=1234||v!=i+1||capture!=1)bad=true;return match&&i%3==1;}
static auto StageFactory() noexcept {stage=stage*10+2;return StagePredicate;}
static std::int64_t StageCapture() noexcept {stage=stage*10+3;return 1;}
static std::int64_t StageFallback() noexcept {stage=stage*10+4;return -7;}
int main(){for(std::size_t n=0;n<=65;++n){
 std::vector<kir_owned_scalar<std::int64_t>> items;items.reserve(n+16);
 std::vector<kir_scalar_ref<std::int64_t>> identities;
 for(std::size_t i=0;i<n;++i){items.emplace_back(static_cast<std::int64_t>(i+1));identities.push_back(items.back().borrow());}
 const auto cap=items.capacity();const auto& xs=items;
 std::int64_t first=-7,last=-7;
 for(std::size_t i=0;i<n;++i)if(i%3==1){if(first==-7)first=static_cast<std::int64_t>(i+1);last=static_cast<std::int64_t>(i+1);}
 const auto left=find_0(xs),right=find_1(xs);
 if(left.F0!=(first!=-7)||right.F0!=(last!=-7)||left.F1!=(first==-7?0:first)||right.F1!=(last==-7?0:last)||find_2(xs)!=first||find_3(xs)!=last)return 1;
 for(int matching=0;matching<2;++matching){match=matching!=0;
 for(int reverse=0;reverse<2;++reverse){stage=0;calls=0;trace=0;bad=false;
 std::uint64_t expected_trace=0;int expected_calls=0;std::int64_t wanted=-7;
 for(std::size_t pos=0;pos<n;++pos){const auto i=reverse?n-pos-1:pos;++expected_calls;expected_trace=expected_trace*131+i+1;if(match&&i%3==1){wanted=static_cast<std::int64_t>(i+1);break;}}
 const auto got=reverse?@REVERSE@:@FORWARD@;
 if(got!=wanted||stage!=1234||calls!=expected_calls||trace!=expected_trace||bad)return 2;
 }}
 if(xs.size()!=n||xs.capacity()!=cap)return 3;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=static_cast<std::int64_t>(i+1)||!xs.at(i).borrow().same(identities.at(i)))return 4;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`
	cpp = append(cpp, []byte(strings.NewReplacer("@FORWARD@", stageCalls[0], "@REVERSE@", stageCalls[1]).Replace(harness))...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
