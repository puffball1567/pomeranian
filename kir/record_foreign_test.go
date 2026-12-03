package kir

import "testing"

func recordForeignModule() Module {
	m := foreignVoidModule()
	m.Name = "record_effects"
	typ := RecordType([]RecordField{{"a", TypeU32}, {"z", TypeU32}})
	mark := func(n uint32) Expression { return ownedCall("v_mark", TypeU32, effectConstant(n)) }
	makeRecord := func() Expression {
		return Expression{Op: "record-new", Type: typ, Fields: []string{"z", "a"}, Arguments: []Expression{mark(1), mark(2)}}
	}
	field := func(e Expression, name string) Expression {
		return Expression{Op: "record-field", Type: TypeU32, Name: name, Arguments: []Expression{e}}
	}
	report := func(a, b Expression) Statement { return voidDiscard(ownedCall("v_record", TypeVoid, a, b)) }
	p := ownedVar("p", typ)
	m.Functions = append(m.Functions, Function{Name: "ConsumeRecord", Symbol: "consume_record", Result: TypeVoid, Parameters: []Value{{Name: "p", Type: typ}, {Name: "v", Type: TypeU32}}, Body: []Statement{report(field(p, "a"), ownedVar("v", TypeU32))}})
	equal := effectBinary("==", TypeBool, makeRecord(), makeRecord())
	value := effectBinary("+", TypeU32, field(p, "a"), mark(3))
	outer := RecordType([]RecordField{{"child", typ}, {"tag", TypeU32}})
	nested := Expression{Op: "record-new", Type: outer, Fields: []string{"tag", "child"}, Arguments: []Expression{mark(3), makeRecord()}}
	child := Expression{Op: "record-field", Type: typ, Name: "child", Arguments: []Expression{nested}}
	bodies := [][]Statement{
		{ownedDeclare("p", makeRecord()), report(field(p, "a"), field(p, "z"))},
		{report(field(makeRecord(), "a"), mark(3))},
		{voidDiscard(ownedCall("consume_record", TypeVoid, makeRecord(), mark(3)))},
		{{Op: "if", Condition: &equal, Then: []Statement{report(effectConstant(7), effectConstant(8))}}},
		{ownedDeclare("p", makeRecord()), {Op: "record-set", Name: "p", Type: typ, Fields: []string{"a"}, Value: &value}, report(field(p, "a"), field(p, "z"))},
		{report(field(child, "z"), mark(4))},
		{voidDiscard(makeRecord())},
		{ownedDeclare("p", makeRecord()), ownedDeclare("copy", p), {Op: "record-set", Name: "p", Type: typ, Fields: []string{"a"}, Value: &value}, report(field(ownedVar("copy", typ), "a"), field(p, "a"))},
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, ownedVar("seed", TypeU32)))}
		for mode, body := range bodies {
			cond := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	}
	return m
}

func TestRecordForeignSequencing(t *testing.T) {
	checkArrayForeignDifferential(t, recordForeignModule(), "testdata/record_effects_oracle.go", 8, 9911)
}
