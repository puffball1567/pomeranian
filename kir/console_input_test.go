package kir

import "testing"

func TestConsoleInputValidation(t *testing.T) {
	byteRead := Expression{Op: "console-read-byte", Type: consoleByteResult()}
	lineRead := Expression{Op: "console-read-line", Type: consoleLineResult(), Arguments: []Expression{
		{Op: "constant", Type: TypeI64, Value: "0"},
	}}
	for _, e := range []Expression{byteRead, lineRead} {
		if err := validateConsoleOperation(e); err != nil {
			t.Fatal(err)
		}
		if !expressionHasForeignEffects(e, nil) {
			t.Fatal("input effect is missing", e.Op)
		}
	}
	badLimit := lineRead
	badLimit.Arguments = []Expression{{Op: "constant", Type: TypeU64, Value: "0"}}
	swapResult := lineRead
	swapResult.Type = consoleByteResult()
	for _, bad := range []Expression{badLimit, swapResult, {Op: "console-read-line", Type: consoleLineResult()}, {
		Op: "console-read-byte", Type: consoleByteResult(), Arguments: lineRead.Arguments,
	}} {
		if validateConsoleOperation(bad) == nil {
			t.Fatal("accepted malformed console input", bad)
		}
	}
}
