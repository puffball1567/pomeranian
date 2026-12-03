package kir

import "testing"

func callbackStorageForeignModule() Module {
	m := functionValueForeignModule()
	m.Name = "callback_storage_effects"
	u := TypeU32
	ref := callableRef("callback", []Type{u, u}, u)
	selectFn := func(tag uint32) Expression { return ownedCall("select_callback", ref.Type, effectConstant(tag)) }
	probe := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), value)
	}
	array := Expression{Op: "array-new", Type: ArrayType(2, ref.Type), Arguments: []Expression{selectFn(1), selectFn(2)}}
	data := callbackStorageValue(selectFn(1), selectFn(2))
	store := ownedVar("data", data.Type)
	path := callbackStoragePath(probe(3, effectConstant(0)))
	plain := callbackStoragePath(effectConstant(0))
	read := pathRead(store, plain)
	seed := ownedVar("seed", u)
	invoke := func(fn Expression) Expression { return callableInvoke(fn, probe(5, seed), probe(6, effectConstant(7))) }
	m.Functions = append(m.Functions, Function{Name: "Storage", Symbol: "make_storage", Result: data.Type, Body: []Statement{ownedReturn(data)}})
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		record := func(v Expression) Statement { return voidDiscard(ownedCall("v_record", TypeVoid, v, seed)) }
		rhs := selectFn(4)
		simple := Expression{Op: "record-new", Type: RecordType([]RecordField{{"callback", ref.Type}, {"value", u}}), Fields: []string{"callback", "value"}, Arguments: []Expression{selectFn(1), probe(2, seed)}}
		field := Expression{Op: "record-field", Type: ref.Type, Name: "callback", Arguments: []Expression{ownedVar("props", simple.Type)}}
		arrayRead := Expression{Op: "array-index", Type: ref.Type, Arguments: []Expression{ownedVar("functions", array.Type), probe(3, effectConstant(0))}}
		index := probe(3, effectConstant(0))
		bodies := [][]Statement{
			{ownedDeclare("props", simple), record(invoke(field))},
			{ownedDeclare("functions", array), record(invoke(arrayRead))},
			{ownedDeclare("data", data), record(invoke(pathRead(store, path)))},
			{ownedDeclare("props", simple), ownedDeclare("saved", field), {Op: "record-set", Name: "props", Type: simple.Type, Fields: []string{"callback"}, Value: &rhs}, record(effectBinary("+", u, invoke(ownedVar("saved", ref.Type)), invoke(field)))},
			{ownedDeclare("functions", array), {Op: "array-set", Name: "functions", Type: array.Type, Index: &index, Value: &rhs}, record(invoke(arrayRead))},
			{ownedDeclare("data", data), {Op: "value-set", Name: "data", Type: data.Type, Path: path, Value: &rhs}, record(invoke(read))},
			{record(invoke(pathRead(ownedCall("make_storage", data.Type), path)))},
			{ownedDeclare("data", data), ownedDeclare("saved", store), {Op: "value-set", Name: "data", Type: data.Type, Path: path, Value: &rhs}, record(invoke(pathRead(ownedVar("saved", data.Type), plain)))},
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, body := range bodies {
			cond := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", u)))
	}
	return m
}
func TestCallbackStorageForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, callbackStorageForeignModule(), "testdata/callback_storage_effects_oracle.go", 8, 9914)
}
