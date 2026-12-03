package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestLazyOwnerJoins(t *testing.T) {
	ownerType := OwnedScalarType(TypeI64)
	owner := ownedVar("owner", ownerType)
	functions := map[string]Function{}
	for name, mode := range map[string]OwnershipMode{"read": OwnershipBorrow, "mutate": OwnershipBorrowMut, "consume": OwnershipConsume} {
		functions[name] = Function{Symbol: name, Parameters: []Value{{Name: "p", Type: ownerType, Ownership: mode}}, Result: TypeI64}
		functions[name+"Bool"] = Function{Symbol: name + "Bool", Parameters: []Value{{Name: "p", Type: ownerType, Ownership: mode}}, Result: TypeBool}
	}
	functions["pair"] = Function{Symbol: "pair", Parameters: []Value{{Name: "a", Type: ownerType, Ownership: OwnershipBorrowMut}, {Name: "b", Type: ownerType, Ownership: OwnershipBorrow}}, Result: TypeI64}
	read, mutate, consume := ownedCall("read", TypeI64, owner), ownedCall("mutate", TypeI64, owner), ownedCall("consume", TypeI64, owner)
	flag := effectBool(true)
	zero := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	choose := func(a, b Expression) Expression { return selectValue(flag, a, b) }
	for _, tc := range []struct {
		name                              string
		e                                 Expression
		reject, moved, readonly, observed bool
	}{
		{"alternative mutations", choose(mutate, mutate), false, false, false, false},
		{"alternative consumes", choose(consume, consume), false, true, false, false},
		{"one path consumes", choose(consume, read), false, true, false, false},
		{"other path consumes", choose(read, consume), false, true, false, false},
		{"consume or mutate", choose(consume, mutate), false, true, false, false},
		{"guard then mutate", selectValue(ownedCall("mutateBool", TypeBool, owner), mutate, read), false, false, false, false},
		{"guard then consume", selectValue(ownedCall("readBool", TypeBool, owner), consume, read), false, true, false, false},
		{"guard consumes before read", selectValue(ownedCall("consumeBool", TypeBool, owner), read, zero), true, false, false, false},
		{"nested alternatives", choose(choose(consume, read), mutate), false, true, false, false},
		{"within call aliases", choose(ownedCall("pair", TypeI64, owner, owner), zero), true, false, false, false},
		{"outer alias", effectBinary("+", TypeI64, choose(mutate, read), read), true, false, false, false},
		{"readonly mutation", choose(mutate, zero), true, false, true, false},
		{"live observation", choose(mutate, zero), true, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{"owner": tc.readonly}, references: map[string]referenceOrigins{}}
			if tc.observed {
				flow.references["view"] = referenceOrigins{"owner"}
			}
			err := validateOwnershipValue(tc.e, &flow, functions)
			if (err != nil) != tc.reject {
				t.Fatal("lazy ownership", err)
			}
			if !tc.reject {
				if flow.moved["owner"] != tc.moved {
					t.Fatal("incorrect join", flow.moved)
				}
				err = validateOwnershipValue(read, &flow, functions)
				if (err != nil) != tc.moved {
					t.Fatal("post-join read", err)
				}
			}
		})
	}
	for _, op := range []string{"&&", "||"} {
		for _, pair := range [][2]string{{"readBool", "mutateBool"}, {"mutateBool", "mutateBool"}, {"readBool", "consumeBool"}, {"consumeBool", "readBool"}, {"consumeBool", "consumeBool"}} {
			flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
			e := effectBinary(op, TypeBool, ownedCall(pair[0], TypeBool, owner), ownedCall(pair[1], TypeBool, owner))
			reject := pair[0] == "consumeBool"
			err := validateOwnershipValue(e, &flow, functions)
			if (err != nil) != reject {
				t.Fatal(op, pair, err)
			}
			if !reject && flow.moved["owner"] != (pair[1] == "consumeBool") {
				t.Fatal("short-circuit join", op, pair)
			}
		}
	}
}

func TestLazyOwnerArgumentBoundary(t *testing.T) {
	for _, typ := range []Type{OwnedScalarType(TypeI64), BoundedBoxType(TypeI64)} {
		p := ownedVar("p", typ)
		e := ownedCall("read", TypeI64, p)
		if !conditionalBoxArgument(e) || validateSelect(selectValue(effectBool(true), e, e)) != nil {
			t.Fatal("direct Box call rejected", typ)
		}
		if conditionalBoxArgument(p) {
			t.Fatal("owner result admitted", typ)
		}
		bad := e
		bad.Arguments = []Expression{{Op: "call", Target: "make", Type: typ}}
		if !conditionalBoxArgument(bad) {
			t.Fatal("temporary owner call argument rejected", typ)
		}
		bad = e
		bad.TypeArguments = []Type{typ}
		if conditionalBoxArgument(bad) {
			t.Fatal("generic owner specialization admitted")
		}
	}
	if !conditionalBoxArgument(ownedRead(ownedNew(effectConstant(1)))) {
		t.Fatal("temporary-owner observation rejected")
	}
	native := NativeObjectType("counter.hpp", "Counter")
	if conditionalBoxArgument(ownedCall("read", TypeI64, Expression{Op: "record-field", Name: "native", Type: native})) {
		t.Fatal("native field contract silently broadened")
	}
	ref := Expression{Op: "ref-new", Type: ScalarRefType(TypeI64), Arguments: []Expression{ownedVar("p", OwnedScalarType(TypeI64))}}
	if !conditionalBoxArgument(ref) || validateSelect(selectValue(effectBool(true), ref, ref)) != nil {
		t.Fatal("stable conditional reference creation rejected")
	}
	ref.Arguments[0] = ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "1"})
	if conditionalBoxArgument(ref) {
		t.Fatal("temporary reference origin admitted")
	}
}

func TestLazyOwnerTransport(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	p := ownedVar("p", owner)
	read := Function{Name: "Read", Symbol: "read", Parameters: []Value{{Name: "p", Type: owner}}, Result: TypeI64, Body: []Statement{ownedReturn(ownedRead(p))}}
	m := Module{Version: Version, Name: "lazy_owners", Memory: MemoryHosted, Entry: "entry", Functions: []Function{read, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("p", ownedNew(Expression{Op: "constant", Type: TypeI64, Value: "42"})), ownedReturn(selectValue(effectBool(true), ownedCall("read", TypeI64, p), ownedRead(p)))}}}}
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable lazy-owner transport", err)
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !strings.Contains(string(cpp), "if (true)") {
		t.Fatal("missing native conditional", err)
	}
}
