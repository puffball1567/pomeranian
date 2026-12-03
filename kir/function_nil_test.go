package kir

import (
	"bytes"
	"testing"
)

func nilFunction(typ Type) Expression { return Expression{Op: "function-nil", Type: typ} }
func nilFunctionTest(e Expression) Expression {
	return Expression{Op: "function-isnil", Type: TypeBool, Arguments: []Expression{e}}
}

func TestFunctionNilValidation(t *testing.T) {
	fn := FunctionType([]Type{TypeU32}, TypeU32)
	for _, e := range []Expression{
		nilFunction(TypeU32), nilFunction(OwnedScalarType(TypeU32)),
		{Op: "function-nil", Type: fn, Arguments: []Expression{effectConstant(0)}},
		{Op: "function-nil", Type: fn, Target: "missing"},
		{Op: "function-nil", Type: fn, Value: "nil"},
		{Op: "function-nil", Type: fn, TypeArguments: []Type{TypeU32}},
		{Op: "function-isnil", Type: TypeBool},
		{Op: "function-isnil", Type: TypeU32, Arguments: []Expression{nilFunction(fn)}},
		nilFunctionTest(effectConstant(0)),
		nilFunctionTest(Expression{Op: "array-new", Type: ArrayType(0, fn)}),
		{Op: "function-isnil", Type: TypeBool, Operator: "==", Arguments: []Expression{nilFunction(fn)}},
	} {
		if validateExpression(Function{}, e, nil, nil, nil) == nil {
			t.Fatalf("invalid nil operation accepted: %+v", e)
		}
	}
	if validBinary(effectBinary("==", TypeBool, nilFunction(fn), nilFunction(fn))) {
		t.Fatal("function-to-function equality accepted")
	}
	if foreignValueType(fn) || foreignValueType(ArrayType(1, fn)) {
		t.Fatal("nullable callable crossed foreign ABI")
	}
}

func TestFunctionNilExecutionAndIdentity(t *testing.T) {
	for _, result := range []Type{TypeVoid, TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		fn := FunctionType(nil, result)
		for _, aggregate := range []bool{false, true} {
			m := functionValueModule()
			f := &m.Functions[0]
			f.Result = TypeBool
			value := ownedVar("fn", fn)
			f.Body = []Statement{{Op: "declare", Name: "fn", Type: fn}}
			if aggregate {
				typ := callbackStorageType(fn)
				f.Body = []Statement{{Op: "declare", Name: "data", Type: typ}}
				value = pathRead(ownedVar("data", typ), callbackStoragePath(effectConstant(0)))
			}
			f.Body = append(f.Body, ownedReturn(nilFunctionTest(value)))
			before, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = Decode(before)
			if err != nil {
				t.Fatal(err)
			}
			for _, backend := range []Backend{BackendGo, BackendCPP} {
				code, err := EmitExecutable(m, backend)
				if err != nil {
					t.Fatal(err)
				}
				if got := runExecutableSource(t, backend, code); got != "true\n" {
					t.Fatal(got)
				}
				after, _, err := Encode(m)
				if err != nil || !bytes.Equal(before, after) {
					t.Fatal("nil emission mutated KIR")
				}
			}
		}
	}
	m := functionValueModule()
	fn := m.Functions[0].Body[0].Type
	for _, e := range []Expression{nilFunction(fn), callableRef("main", []Type{TypeU32}, TypeU32)} {
		m.Functions[0].Result = TypeBool
		m.Functions[0].Body = []Statement{ownedReturn(nilFunctionTest(e))}
		for _, backend := range []Backend{BackendGo, BackendCPP} {
			code, err := EmitExecutable(m, backend)
			if err != nil {
				t.Fatal(err)
			}
			want := "false\n"
			if e.Op == "function-nil" {
				want = "true\n"
			}
			if got := runExecutableSource(t, backend, code); got != want {
				t.Fatal(got)
			}
		}
	}
}

func TestFunctionNilOwnedGuardNativeSafety(t *testing.T) {
	m := functionValueModule()
	m.Memory = MemoryHosted
	m.Functions[1].Symbol = "callback"
	x := ownedVar("x", TypeU32)
	m.Functions[1].Body = []Statement{ownedDeclare("owner", ownedNew(x)), ownedReturn(ownedRead(ownedVar("owner", OwnedScalarType(TypeU32))))}
	ref := callableRef("callback", []Type{TypeU32}, TypeU32)
	f := ownedVar("f", ref.Type)
	empty := nilFunction(ref.Type)
	isNil := nilFunctionTest(f)
	m.Functions[0].Body = []Statement{{Op: "declare", Name: "f", Type: ref.Type}, {Op: "if", Condition: &isNil, Then: []Statement{ownedAssign("f", ref)}}, ownedDeclare("value", callableInvoke(f, effectConstant(42))), ownedAssign("f", empty), {Op: "if", Condition: &isNil, Then: []Statement{ownedReturn(ownedVar("value", TypeU32))}}, ownedReturn(effectConstant(0))}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main(){for(unsigned i=0;i<1024;++i){if(result()!=42)return 91;}std::puts(\"42\");}\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte("42\n"))
	code, err := EmitExecutable(m, BackendGo)
	if err != nil {
		t.Fatal(err)
	}
	if got := runExecutableSource(t, BackendGo, code); got != "42\n" {
		t.Fatal(got)
	}
}
