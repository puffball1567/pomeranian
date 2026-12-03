package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestMapSnapshotsValidationAndEmission(t *testing.T) {
	keys := []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeString}
	values := append(append([]Type(nil), keys...), TypeF32, TypeF64)
	profiles := 0
	for _, k := range keys {
		for _, v := range values {
			for _, op := range []string{"map-keys", "map-values"} {
				element := k
				if op == "map-values" {
					element = v
				}
				typ := MapType(k, v)
				e := Expression{Op: op, Type: DynamicArrayType(element), Arguments: []Expression{ownedVar("input", typ)}}
				f := Function{Name: "Snapshot", Symbol: "snapshot", Parameters: []Value{{Name: "input", Type: typ}}, Result: e.Type, Body: []Statement{voidDiscard(e), ownedReturn(e)}}
				m := Module{Version: Version, Name: "snapshots", Memory: MemoryHosted, Entry: "entry", Functions: []Function{f, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "0"})}}}}
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(k, v, op, err)
				}
				decoded, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(decoded)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("unstable snapshot transport", err)
				}
				if _, err = EmitCPP(decoded); err != nil {
					t.Fatal(err)
				}
				if _, err = EmitGo(decoded, "snapshot"); err == nil {
					t.Fatal("snapshot escaped retained Go")
				}
				decoded.Memory = ""
				if Validate(decoded) == nil {
					t.Fatal("snapshot escaped hosted storage")
				}
				code := emitCPPMap(e, []string{"input()"})
				if strings.Count(code, "input()") != 1 || !strings.Contains(code, "const auto& kir_map_arg0") || !strings.Contains(code, "kir_map_out.reserve(kir_map_arg0.size())") || strings.Contains(code, "kir_trap") || strings.Contains(code, "std::sort") {
					t.Fatal("lost one-time read, owning output or unspecified order", code)
				}
				profiles++
			}
		}
	}
	t.Logf("%d snapshot signatures: all 120 concrete Map key/value combinations, both operations", profiles)
}

func TestMapSnapshotsRejections(t *testing.T) {
	base := Expression{Op: "map-keys", Type: DynamicArrayType(TypeI64), Arguments: []Expression{ownedVar("input", MapType(TypeI64, TypeString))}}
	for _, mutate := range []func(*Expression){
		func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Arguments = append(e.Arguments, e.Arguments[0]) }, func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) }, func(e *Expression) { e.Type = DynamicArrayType(TypeString) }, func(e *Expression) { e.Op = "map-values" },
		func(e *Expression) { e.Name = "bad" }, func(e *Expression) { e.Value = "bad" }, func(e *Expression) { e.Target = "bad" }, func(e *Expression) { e.Operator = "bad" }, func(e *Expression) { e.Intrinsic = "bad" }, func(e *Expression) { e.Fields = []string{"bad"} }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
	} {
		e := base
		e.Arguments = append([]Expression(nil), base.Arguments...)
		mutate(&e)
		if validateMap(e) == nil {
			t.Fatal("invalid snapshot accepted", e)
		}
	}
	ownerType := OwnedScalarType(TypeI64)
	owner := ownedVar("owner", ownerType)
	table := MapType(TypeI64, TypeString)
	functions := map[string]Function{"read": {Symbol: "read", Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipBorrow}}, Result: table}, "consume": {Symbol: "consume", Parameters: []Value{{Name: "owner", Type: ownerType, Ownership: OwnershipConsume}}, Result: TypeI64}}
	for _, op := range []string{"map-keys", "map-values"} {
		element := TypeI64
		if op == "map-values" {
			element = TypeString
		}
		snap := Expression{Op: op, Type: DynamicArrayType(element), Arguments: []Expression{ownedCall("read", table, owner)}}
		outer := effectBinary("+", TypeI64, Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{snap}}, ownedCall("consume", TypeI64, owner))
		flow := ownershipFlow{types: map[string]Type{"owner": ownerType}, modes: map[string]OwnershipMode{"owner": OwnershipValue}, moved: map[string]bool{}, readOnly: map[string]bool{}, references: map[string]referenceOrigins{}}
		if validateOwnershipValue(outer, &flow, functions) == nil {
			t.Fatal("snapshot hid enclosing alias conflict", op)
		}
	}
}

func TestMapDiscardCalls(t *testing.T) {
	typ := MapType(TypeI64, TypeString)
	input := ownedVar("table", typ)
	key := Expression{Op: "constant", Type: TypeI64, Value: "0"}
	value := Expression{Op: "string-literal", Type: TypeString, Value: ""}
	body := []Statement{}
	for _, e := range []Expression{
		{Op: "map-new", Type: typ}, {Op: "map-set", Type: typ, Arguments: []Expression{input, key, value}}, {Op: "map-delete", Type: typ, Arguments: []Expression{input, key}}, {Op: "map-get", Type: mapGetResult(TypeString), Arguments: []Expression{input, key}}, {Op: "map-has", Type: TypeBool, Arguments: []Expression{input, key}}, {Op: "map-len", Type: TypeI64, Arguments: []Expression{input}},
	} {
		body = append(body, voidDiscard(e))
	}
	m := Module{Version: Version, Name: "discard", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Discard", Symbol: "discard", Parameters: []Value{{Name: "table", Type: typ}}, Result: TypeVoid, Body: body}, {Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(key)}}}}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
}
