package kir

import "testing"

func TestFunctionCoalesceValidation(t *testing.T) {
	typ := FunctionType([]Type{TypeU32}, TypeU32)
	value := nilFunction(typ)
	valid := Expression{Op: "function-coalesce", Type: typ, Arguments: []Expression{value, value}}
	if err := validateFunctionCoalesce(valid); err != nil {
		t.Fatal(err)
	}
	cases := []Expression{{Op: "function-coalesce", Type: TypeU32, Arguments: []Expression{effectConstant(1), effectConstant(2)}}, {Op: "function-coalesce", Type: typ}, {Op: "function-coalesce", Type: typ, Arguments: []Expression{value, nilFunction(FunctionType(nil, TypeVoid))}}}
	bad := valid
	bad.Target = "unexpected"
	cases = append(cases, bad)
	for _, e := range cases {
		if validateFunctionCoalesce(e) == nil {
			t.Fatalf("invalid coalescing accepted: %+v", e)
		}
	}
}

func TestFunctionCoalesceExecution(t *testing.T) {
	for _, empty := range []bool{false, true} {
		m := functionValueModule()
		ref := callableRef("main", []Type{TypeU32}, TypeU32)
		left := ref
		if empty {
			left = nilFunction(ref.Type)
		}
		coalesce := Expression{Op: "function-coalesce", Type: ref.Type, Arguments: []Expression{left, ref}}
		m.Functions[0].Result = TypeBool
		m.Functions[0].Body = []Statement{ownedReturn(nilFunctionTest(coalesce))}
		for _, backend := range []Backend{BackendGo, BackendCPP} {
			code, err := EmitExecutable(m, backend)
			if err != nil {
				t.Fatal(err)
			}
			if got := runExecutableSource(t, backend, code); got != "false\n" {
				t.Fatal(got)
			}
		}
	}
}
