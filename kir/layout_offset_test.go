package kir

import (
	"strings"
	"testing"
)

func TestLayoutOffsetContract(t *testing.T) {
	inner := RecordType([]RecordField{{Name: "small", Type: TypeU8}, {Name: "value", Type: TypeI64}})
	typ := RecordType([]RecordField{{Name: "inner", Type: inner}, {Name: "tag", Type: TypeBool}})
	e := Expression{Op: "layout-offset", Type: TypeI64, Name: "inner.value", TypeArguments: []Type{typ}}
	m := testRecordModule()
	m.Functions = []Function{{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(e)}}}
	out, err := EmitCPP(m)
	if err != nil || strings.Count(emitCPPLayoutQuery(e), "offsetof(") != 2 || !strings.Contains(string(out), "#include <cstddef>") {
		t.Fatalf("offset emit: %v", err)
	}
	if _, err := EmitGo(m, "sample"); err == nil {
		t.Fatal("Go layout substitution")
	}
	for _, name := range []string{"", "missing", "inner.missing", "inner.value.more", "inner..value", "inner.value)", "inner.value;"} {
		e.Name = name
		if validateLayoutQuery(e) == nil {
			t.Fatalf("invalid path %s", name)
		}
	}
	e.Name = "inner.value"
	e.Arguments = []Expression{{Op: "constant", Type: TypeI64, Value: "0"}}
	if validateLayoutQuery(e) == nil {
		t.Fatal("runtime operand")
	}
}
