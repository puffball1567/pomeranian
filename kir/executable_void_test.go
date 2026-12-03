package kir

import (
	"bytes"
	"testing"
)

func TestVoidExecutableEntry(t *testing.T) {
	module := Module{Version: Version, Name: "task", Entry: "work", Functions: []Function{
		{Name: "main", Symbol: "work", Result: TypeVoid, ExportC: true, Body: []Statement{{Op: "return"}}},
	}}
	for _, test := range []struct {
		backend Backend
		driver  string
		print   string
	}{
		{BackendCPP, "int main(){kir_executable_0(); return 0;}", "std::printf"},
		{BackendGo, "func main(){kir_callable_0()}", "kir_console"},
	} {
		code, err := EmitExecutable(module, test.backend)
		if err != nil || !bytes.Contains(code, []byte(test.driver)) || bytes.Contains(code, []byte(test.print)) {
			t.Fatalf("%s void driver: %v\n%s", test.backend, err, code)
		}
	}
}
