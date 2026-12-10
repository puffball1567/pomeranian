package kir

import (
	"strings"
	"testing"
)

func ownedArrayForEachModule(indexed bool) Module {
	m := ownedArrayCallbackModule("dynamic-box-count-if", indexed)
	cb := &m.Functions[len(m.Functions)-1]
	cb.Result = TypeVoid
	cb.Body = nil
	f := &m.Functions[3]
	e := *f.Body[0].Value
	e.Op, e.Type = "dynamic-box-for-each", TypeVoid
	params := []Type{TypeI64}
	if indexed {
		params = append(params, TypeI64)
	}
	e.Arguments[1].Type = FunctionType(params, TypeVoid)
	f.Body = []Statement{{Op: "discard", Value: &e}, ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}
	return m
}

func TestOwnedArrayForEachContracts(t *testing.T) {
	for _, indexed := range []bool{false, true} {
		m := ownedArrayForEachModule(indexed)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		f := InferOwnership(m).Functions[3]
		if f.Parameters[0].Ownership != OwnershipBorrow {
			t.Fatal("forEach must borrow read-only", f.Parameters)
		}
		if !foreignStatefulFunctions(map[string]Function{f.Symbol: f})[f.Symbol] {
			t.Fatal("visitor effects lost")
		}
		for _, edit := range []func(*Expression){
			func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeI64 },
			func(e *Expression) { e.Target = "unrelated" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
			func(e *Expression) { e.Arguments[1] = ownedVar("nullable", e.Arguments[1].Type) },
			func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64}, TypeBool) },
			func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeI64, TypeU64}, TypeVoid) },
			func(e *Expression) { e.Arguments[1].Type = FunctionType([]Type{TypeBool}, TypeVoid) },
		} {
			e := *f.Body[0].Value
			e.Arguments = append([]Expression(nil), e.Arguments...)
			edit(&e)
			if err := validateOwnedArrayAccess(e); err == nil {
				t.Fatal("malformed visitor accepted", e)
			}
		}
	}
}

func TestOwnedArrayForEachNativeSafety(t *testing.T) {
	m := ownedArrayForEachModule(true)
	f := &m.Functions[3]
	fn := f.Body[0].Value.Arguments[1].Type
	fallback := f.Body[0].Value.Arguments[1]
	f.Parameters = append(f.Parameters, Value{Name: "cb", Type: fn})
	f.Body[0].Value.Arguments[1] = Expression{Op: "function-coalesce", Type: fn, Arguments: []Expression{ownedVar("cb", fn), fallback}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
static std::int64_t visits=0;static std::uint64_t trace=0;static bool bad=false;
static void Track(std::int64_t v,std::int64_t i) noexcept {++visits;trace=trace*131+static_cast<std::uint64_t>(i+1);if(v!=i*3)bad=true;}
int main(){for(std::size_t n=0;n<=65;++n){
 std::vector<kir_owned_scalar<std::int64_t>> items;items.reserve(n+16);
 std::vector<kir_scalar_ref<std::int64_t>> identities;
 for(std::size_t i=0;i<n;++i){items.emplace_back(static_cast<std::int64_t>(i*3));identities.push_back(items.back().borrow());}
 const auto cap=items.capacity();visits=0;trace=0;bad=false;
 std::uint64_t expected=0;for(std::size_t i=0;i<n;++i)expected=expected*131+i+1;
 if(ACCESS(items,Track)!=42||visits!=static_cast<std::int64_t>(n)||trace!=expected||bad||items.size()!=n||items.capacity()!=cap)return 1;
 for(std::size_t i=0;i<n;++i)if(items.at(i).read()!=static_cast<std::int64_t>(i*3)||!items.at(i).borrow().same(identities.at(i)))return 2;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	// Use the actual symbol from the independently ownership-inferred wrapper.
	cpp = []byte(strings.ReplaceAll(string(cpp), "ACCESS", f.Symbol))
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
