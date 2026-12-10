package kir

import (
	"fmt"
	"strings"
	"testing"
)

func TestOwnedArrayFoldNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for i, op := range []string{"dynamic-box-reduce", "dynamic-box-reduce-right"} {
		part := ownedArrayFoldModule(op, true)
		f, cb := part.Functions[3], part.Functions[len(part.Functions)-1]
		f.Name, f.Symbol = fmt.Sprintf("fold_%d", i), fmt.Sprintf("fold_%d", i)
		cb.Name, cb.Symbol = f.Name+"_step", f.Symbol+"_step"
		f.Body[0].Value.Arguments[1].Target = cb.Symbol
		m.Functions = append(m.Functions, f, cb)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	e := *ownedArrayFoldModule("dynamic-box-reduce", true).Functions[3].Body[0].Value
	e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "1"})
	e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeI64, TypeI64, TypeI64}, TypeI64)
	if err := validateOwnedArrayAccess(e); err != nil {
		t.Fatal(err)
	}
	staged := emitCPPOwnedArrayFold(e, []string{"StageInput(xs)", "StageFactory()", "StageSeed()", "StageCapture()"})
	harness := `
#include <cstdio>
static int stage=0,calls=0;static bool bad=false;
static const std::vector<kir_owned_scalar<std::int64_t>>& StageInput(const std::vector<kir_owned_scalar<std::int64_t>>& xs) noexcept {stage=stage*10+1;return xs;}
static std::int64_t StageStep(std::int64_t capture,std::int64_t a,std::int64_t v,std::int64_t i) noexcept {++calls;if(stage!=1234||v!=i+1)bad=true;return a*10+v+capture;}
static auto StageFactory() noexcept {stage=stage*10+2;return StageStep;}
static std::int64_t StageCapture() noexcept {stage=stage*10+3;return 1;}
static std::int64_t StageSeed() noexcept {stage=stage*10+4;return 7;}
int main(){for(std::size_t n=0;n<=5;++n){
 std::vector<kir_owned_scalar<std::int64_t>> items;items.reserve(16);
 std::vector<kir_scalar_ref<std::int64_t>> identities;
 for(std::size_t i=0;i<n;++i){items.emplace_back(static_cast<std::int64_t>(i+1));identities.push_back(items.back().borrow());}
 const auto cap=items.capacity();const auto& xs=items;
 std::int64_t left=7,right=7;
 for(std::size_t i=0;i<n;++i){left=left*10+static_cast<std::int64_t>(i+1);right=right*10+static_cast<std::int64_t>(n-i);}
 if(fold_0(xs)!=left||fold_1(xs)!=right||xs.size()!=n||xs.capacity()!=cap)return 1;
 stage=0;calls=0;bad=false;std::int64_t staged_want=7;
 for(std::size_t i=0;i<n;++i)staged_want=staged_want*10+static_cast<std::int64_t>(i+2);
 const auto staged=@STAGED@;
 if(staged!=staged_want||stage!=1234||calls!=static_cast<int>(n)||bad)return 3;
 for(std::size_t i=0;i<n;++i)if(xs.at(i).read()!=static_cast<std::int64_t>(i+1)||!xs.at(i).borrow().same(identities.at(i)))return 2;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`
	cpp = append(cpp, []byte(strings.ReplaceAll(harness, "@STAGED@", staged))...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
