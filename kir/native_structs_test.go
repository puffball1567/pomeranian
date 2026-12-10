package kir

import (
	"strings"
	"testing"
)

func TestNativeStructLocals(t *testing.T) {
	packet := Type(`native-struct:Packet:[{"name":"tag","type":"u8"},{"name":"timestamp","type":"u64"}]`)
	local := Expression{Op: "variable", Type: packet, Name: "packet"}
	initial := Expression{Op: "native-struct-new", Type: packet}
	tag := Expression{Op: "constant", Type: TypeU8, Value: "1"}
	write := Expression{Op: "native-struct-write", Type: TypeVoid, Name: "tag", Arguments: []Expression{local, tag}}
	read := Expression{Op: "native-struct-read", Type: TypeU8, Name: "tag", Arguments: []Expression{local}}
	otherOrder := Expression{Op: "native-struct-new", Type: packet, Fields: []string{"timestamp", "tag"},
		Arguments: []Expression{{Op: "constant", Type: TypeU64, Value: "42"}, tag}}
	for _, example := range []struct {
		name     string
		initial  *Expression
		readOnly bool
		want     string
	}{
		{"initialized mutable", &initial, false, ""},
		{"requires initializer", nil, false, "initialized local"},
		{"read-only member", &initial, true, "mutable local"},
		{"designator order", &otherOrder, false, "declaration order"},
	} {
		t.Run(example.name, func(t *testing.T) {
			m := Module{Version: Version, Name: "structs", Entry: "result", Functions: []Function{{
				Name: "result", Symbol: "result", ExportC: true, Result: TypeU8, Body: []Statement{
					{Op: "declare", Name: "packet", Type: packet, Value: example.initial, ReadOnly: example.readOnly},
					{Op: "discard", Value: &write},
					{Op: "return", Value: &read},
				},
			}}}
			if example.want != "" {
				if err := Validate(m); err == nil || !strings.Contains(err.Error(), example.want) {
					t.Fatalf("wanted %q, got %v", example.want, err)
				}
				return
			}
			cpp, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(cpp), "std::uint8_t tag;\n  std::uint64_t timestamp;") {
				t.Fatalf("C++ lost native declaration order: %v", err)
			}
			if _, err = EmitGo(m, "structs"); err == nil || !strings.Contains(err.Error(), "requires the C++ target") {
				t.Fatalf("Go target accepted native layout: %v", err)
			}
		})
	}
}

func TestNativeStructPreservesNativeMemberEvaluation(t *testing.T) {
	packet := Type(`native-struct:Packet:[{"name":"tag","type":"u8"},{"name":"next","type":"u8"}]`)
	local := Expression{Op: "variable", Type: packet, Name: "packet"}
	call := Expression{Op: "call", Type: TypeU8, Target: "stateful"}
	write := Expression{Op: "native-struct-write", Type: TypeVoid, Name: "tag", Arguments: []Expression{local, call}}
	read := Expression{Op: "native-struct-read", Type: TypeU8, Name: "tag", Arguments: []Expression{local}}
	initialize := Expression{Op: "native-struct-new", Type: packet, Fields: []string{"tag", "next"}, Arguments: []Expression{call, call}}
	effects := map[string]bool{"stateful": true}
	if needsCPPSequencing(write, effects) || needsCPPSequencing(initialize, effects) || !cppValueSequenceArgument(read) {
		t.Fatal("native member operations lost scalar ordering or attempted to copy the lvalue")
	}
}

func TestNativeStructSignatureOnlyType(t *testing.T) {
	packet := Type(`native-struct:m1/Packet:[{"name":"tag","type":"u8"}]`)
	zero := Expression{Op: "constant", Type: TypeU8, Value: "0"}
	module := Module{Version: Version, Name: "structs", Entry: "result", Functions: []Function{
		{
			Name: "ignore", Symbol: "ignore", Parameters: []Value{{Name: "packet", Type: packet}},
			Result: TypeU8, Body: []Statement{{Op: "return", Value: &zero}},
		},
		{
			Name: "result", Symbol: "result", Result: TypeU8, ExportC: true,
			Body: []Statement{{Op: "return", Value: &zero}},
		},
	}}
	cpp, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	name := cppNativeStructName(packet)
	declaration := strings.Index(string(cpp), "struct "+name+" {")
	parameter := strings.Index(string(cpp), "("+name+" ")
	if declaration < 0 || parameter < 0 || declaration >= parameter {
		t.Fatalf("expected %s to be defined before the function signature", name)
	}

	module.Functions[0].Parameters[0].Ownership = OwnershipBorrow
	if err := Validate(module); err == nil {
		t.Fatal("a borrowed native struct parameter passed validation")
	}

	module.Functions[0].Parameters[0].Ownership = OwnershipValue
	module.Functions[0].ExportC = true
	if err := Validate(module); err == nil || !strings.Contains(err.Error(), "C ABI") {
		t.Fatalf("expected the C ABI to reject a native struct parameter, got %v", err)
	}
}
