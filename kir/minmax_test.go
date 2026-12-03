package kir

import "testing"

func minMax(op string, typ Type, args ...Expression) Expression {
	return Expression{Op: "minmax", Operator: op, Type: typ, Arguments: args}
}

func TestMinMaxValidation(t *testing.T) {
	for _, e := range []Expression{
		minMax("min", TypeU32), minMax("other", TypeU32, effectConstant(1)),
		minMax("min", TypeBool, Expression{Op: "constant", Type: TypeBool, Value: "true"}),
		minMax("max", TypeConstInt, Expression{Op: "constant", Type: TypeConstInt, Value: "1"}),
		minMax("min", TypeU8, Expression{Op: "constant", Type: TypeU8, Value: "1"}, Expression{Op: "constant", Type: TypeConstInt, Value: "256"}),
		minMax("min", TypeU32, Expression{Op: "constant", Type: TypeI32, Value: "1"}),
		minMax("max", TypeU32, ownedRead(ownedNew(effectConstant(1)))),
	} {
		if validateExpression(Function{}, e, nil, nil, nil) == nil {
			t.Fatalf("accepted invalid minmax: %+v", e)
		}
	}
	for _, field := range []string{"name", "target", "value", "intrinsic", "types"} {
		e := minMax("min", TypeU32, effectConstant(1))
		switch field {
		case "name":
			e.Name = "x"
		case "target":
			e.Target = "x"
		case "value":
			e.Value = "1"
		case "intrinsic":
			e.Intrinsic = "x"
		case "types":
			e.TypeArguments = []Type{TypeU32}
		}
		if validateExpression(Function{}, e, nil, nil, nil) == nil {
			t.Fatal("accepted unrelated", field)
		}
	}
}

func TestMinMaxOwnedBodyNativeSafety(t *testing.T) {
	m := functionValueModule()
	m.Memory = MemoryHosted
	m.Functions[1].Symbol = "callback"
	x := ownedVar("x", TypeU32)
	m.Functions[1].Body = []Statement{ownedDeclare("owner", ownedNew(x)), ownedReturn(ownedRead(ownedVar("owner", OwnedScalarType(TypeU32))))}
	m.Functions[0].Body = []Statement{ownedReturn(minMax("min", TypeU32, ownedCall("callback", TypeU32, effectConstant(42)), ownedCall("callback", TypeU32, effectConstant(99))))}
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
