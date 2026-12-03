package kir

import "testing"

func TestConsoleValuesValidation(t *testing.T) {
	const op = "console-write-values"
	flag := Expression{Type: TypeBool}
	value := Expression{Type: TypeString}
	valid := Expression{Op: op, Type: TypeBool, Arguments: []Expression{flag, flag, value, {Type: TypeU64}, {Type: TypeF32}, flag}}
	if err := validateConsoleOperation(valid); err != nil {
		t.Fatal(err)
	}
	if !expressionHasForeignEffects(valid, nil) {
		t.Fatal("mixed console output is missing its I/O effect")
	}
	for _, args := range [][]Expression{
		{flag, flag},
		{value, flag, value},
		{flag, flag, {Type: ArrayType(1, TypeU8)}},
		{flag, flag, {Type: ParameterType("T")}},
		make([]Expression, 67),
	} {
		invalid := valid
		invalid.Arguments = args
		if err := validateConsoleOperation(invalid); err == nil {
			t.Fatalf("accepted malformed console output with %d operands", len(args))
		}
	}
	valid.Arguments = []Expression{flag, flag, {Type: ParameterType("T")}}
	fn := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "number"}}}
	if err := validateFunctionConsoleOperation(fn, valid); err != nil {
		t.Fatal(err)
	}
}
