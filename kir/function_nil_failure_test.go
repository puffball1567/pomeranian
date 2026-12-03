package kir

import "testing"

func TestFunctionNilFailureOrder(t *testing.T) {
	m := functionNilForeignModule()
	u := TypeU32
	fn := FunctionType([]Type{u, u}, u)
	empty := nilFunction(fn)
	probe := func(tag, value uint32) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), effectConstant(value))
	}
	factory := ownedCall("maybe_callback", fn, effectConstant(3), effectConstant(0))
	m.Functions = append(m.Functions, Function{Name: "logical_target", Symbol: "logical_target", Parameters: []Value{{Name: "a", Type: TypeBool, Ownership: OwnershipValue}, {Name: "b", Type: u, Ownership: OwnershipValue}}, Result: u, Body: []Statement{ownedReturn(ownedVar("b", u))}})
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		arrayType := ArrayType(1, fn)
		read := Expression{Op: "array-index", Type: fn, Arguments: []Expression{ownedVar("fs", arrayType), probe(3, 0)}}
		divide := effectBinary("/", u, probe(1, 1), probe(2, 0))
		logical := effectBinary("||", TypeBool, effectBinary("==", TypeBool, divide, effectConstant(0)), Expression{Op: "constant", Type: TypeBool, Value: "true"})
		integers := ArrayType(1, u)
		badRead := Expression{Op: "array-index", Type: u, Arguments: []Expression{ownedVar("numbers", integers), probe(1, 2)}}
		negative := Expression{Op: "convert", Type: TypeI32, Target: string(TypeI32), Arguments: []Expression{probe(2, ^uint32(0))}}
		shift := effectBinary("<<", u, probe(1, 1), negative)
		bodies := [][]Statement{
			{voidDiscard(callableInvoke(empty, probe(1, 1), probe(2, 2)))},
			{voidDiscard(callableInvoke(factory, probe(1, 1), probe(2, 2)))},
			{{Op: "declare", Name: "fs", Type: arrayType}, voidDiscard(callableInvoke(read, probe(1, 1), probe(2, 2)))},
			{voidDiscard(callableInvoke(empty, divide, probe(4, 4)))},
			{voidDiscard(callableInvoke(factory, probe(4, 4), divide))},
			{voidDiscard(ownedCall("callback", u, divide, probe(4, 4)))},
			{voidDiscard(ownedCall("logical_target", u, logical, probe(4, 4)))},
			{{Op: "declare", Name: "numbers", Type: integers}, voidDiscard(callableInvoke(empty, badRead, probe(4, 4)))},
			{voidDiscard(callableInvoke(empty, shift, probe(4, 4)))},
			{voidDiscard(callableInvoke(empty, ownedCall("callback", u, divide, probe(4, 4)), probe(5, 5)))},
		}
		f.Body = nil
		for mode, body := range bodies {
			cond := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &cond, Then: body})
		}
		f.Body = append(f.Body, ownedReturn(effectConstant(0)))
	}
	checkNativeFailureTrace(t, m, "testdata/function_nil_failure_oracle.go", 10)
	t.Log("10 pre-trap traces agree with independent Go at C++ O0/O2: nil callee, direct/nested calls, arithmetic, indexing and short-circuit boundaries")
}
