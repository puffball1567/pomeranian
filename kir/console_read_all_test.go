package kir

import "testing"

func TestConsoleReadAllValidation(t *testing.T) {
	for _, op := range []string{"console-read-all-bytes", "console-read-all-text"} {
		valid := Expression{Op: op, Type: consoleReadAllResult(op), Arguments: []Expression{{Type: TypeI64}}}
		if err := validateConsoleOperation(valid); err != nil {
			t.Fatal(err)
		}
		if !expressionHasForeignEffects(valid, nil) {
			t.Fatalf("%s is missing its I/O effect", op)
		}
		for _, invalid := range []Expression{
			{Op: op, Type: valid.Type},
			{Op: op, Type: valid.Type, Arguments: []Expression{{Type: TypeU64}}},
			{Op: op, Type: consoleReadBytesResult(), Arguments: valid.Arguments},
			{Op: op, Type: valid.Type, Arguments: valid.Arguments, Value: "invalid"},
		} {
			if err := validateConsoleOperation(invalid); err == nil {
				t.Fatalf("%s accepted invalid expression: %+v", op, invalid)
			}
		}
	}
}
