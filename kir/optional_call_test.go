package kir

import "testing"

func TestOptionalCallValidation(t *testing.T) {
	fn := FunctionType([]Type{TypeU32}, TypeU32)
	valid := Expression{Op: "optional-call", Type: TypeVoid, Arguments: []Expression{nilFunction(fn), effectConstant(1)}}
	if err := validateOptionalCall(valid, nil); err != nil {
		t.Fatal(err)
	}
	cases := []Expression{{Op: "optional-call", Type: TypeVoid}, {Op: "optional-call", Type: TypeU32, Arguments: valid.Arguments}, {Op: "optional-call", Type: TypeVoid, Arguments: []Expression{nilFunction(fn)}}}
	bad := valid
	bad.Target = "unknown"
	cases = append(cases, bad)
	for _, e := range cases {
		if validateOptionalCall(e, nil) == nil {
			t.Fatalf("invalid optional call accepted: %+v", e)
		}
	}
}

func TestOptionalCallExecution(t *testing.T) {
	for _, empty := range []bool{false, true} {
		m := functionValueModule()
		ref := callableRef("main", []Type{TypeU32}, TypeU32)
		callee := ref
		if empty {
			callee = nilFunction(ref.Type)
		}
		call := Expression{Op: "optional-call", Type: TypeVoid, Arguments: []Expression{callee, effectConstant(3)}}
		m.Functions[0].Body = []Statement{voidDiscard(call), ownedReturn(effectConstant(42))}
		for _, backend := range []Backend{BackendGo, BackendCPP} {
			code, err := EmitExecutable(m, backend)
			if err != nil {
				t.Fatal(err)
			}
			if got := runExecutableSource(t, backend, code); got != "42\n" {
				t.Fatal(got)
			}
		}
	}
}
