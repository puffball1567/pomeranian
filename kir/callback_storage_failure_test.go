package kir

import "testing"

func TestCallbackStorageFailureOrder(t *testing.T) {
	m := callbackStorageForeignModule()
	fn := FunctionType([]Type{TypeU32, TypeU32}, TypeU32)
	selectFn := func(tag uint32) Expression { return ownedCall("select_callback", fn, effectConstant(tag)) }
	probe := func(tag, value uint32) Expression {
		return ownedCall("switch_probe", TypeU32, effectConstant(tag), effectConstant(value))
	}
	data := callbackStorageValue(selectFn(1), selectFn(2))
	array := Expression{Op: "array-new", Type: ArrayType(2, fn), Arguments: []Expression{selectFn(1), selectFn(2)}}
	bad := probe(3, 2)
	path := callbackStoragePath(bad)
	rhs := selectFn(4)
	call := func(f Expression) Statement { return voidDiscard(callableInvoke(f, probe(5, 1), probe(6, 7))) }
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		bodies := [][]Statement{
			{ownedDeclare("data", data), call(pathRead(ownedVar("data", data.Type), path))},
			{ownedDeclare("fs", array), call(Expression{Op: "array-index", Type: fn, Arguments: []Expression{ownedVar("fs", array.Type), bad}})},
			{ownedDeclare("data", data), {Op: "value-set", Name: "data", Type: data.Type, Path: path, Value: &rhs}},
			{ownedDeclare("fs", array), {Op: "array-set", Name: "fs", Type: array.Type, Index: &bad, Value: &rhs}},
			{call(pathRead(ownedCall("make_storage", data.Type), path))},
		}
		f.Body = nil
		for mode, body := range bodies {
			cond := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(effectConstant(0)))
	}
	checkNativeFailureTrace(t, m, "testdata/callback_storage_failure_oracle.go", 5)
	t.Log("5 pre-trap traces: stored callback selection, invalid array/mixed writes and temporary roots match independent Go at C++ O0/O2")
}
