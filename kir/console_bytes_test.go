package kir

import "testing"

func TestConsoleBytesValidation(t *testing.T) {
	read := Expression{Op: "console-read-bytes", Type: consoleReadBytesResult(), Arguments: []Expression{
		{Op: "constant", Type: TypeI64, Value: "16"},
	}}
	write := Expression{Op: "console-write-bytes", Type: consoleWriteBytesResult(), Arguments: []Expression{
		{Op: "variable", Name: "bytes", Type: DynamicArrayType(TypeU8)},
		{Op: "constant", Type: TypeBool, Value: "false"},
	}}
	for _, e := range []Expression{read, write} {
		if err := validateConsoleOperation(e); err != nil {
			t.Fatal(err)
		}
		if !expressionHasForeignEffects(e, nil) {
			t.Fatal("console byte operation lacks an I/O effect", e.Op)
		}
	}
	badRead := read
	badRead.Type = consoleByteResult()
	badWrite := write
	badWrite.Arguments = append([]Expression(nil), write.Arguments...)
	badWrite.Arguments[0].Type = DynamicArrayType(TypeI8)
	for _, e := range []Expression{badRead, badWrite, {Op: "console-read-bytes", Type: consoleReadBytesResult()}} {
		if validateConsoleOperation(e) == nil {
			t.Fatal("accepted invalid console byte operation", e)
		}
	}
}
