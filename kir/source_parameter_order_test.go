package kir

import (
	"strings"
	"testing"
)

func TestSourceParameterOrderKIR(t *testing.T) {
	const input = `{"version":2,"name":"orders","entry":"result","functions":[
	  {"name":"width","symbol":"width","result":"i64",
	   "parameters":[{"name":"last","type":"i64","ownership":"value"},{"name":"first","type":"i64","ownership":"value"}],
	   "parameterMinimums":{"first":"-2"},"parameterOrders":{"first":{"upper":"last","strict":true}},
	   "body":[{"op":"return","value":{"op":"variable","type":"i64","name":"last"}}]},
	  {"name":"result","symbol":"result","result":"i64","exportC":true,
	   "body":[{"op":"return","value":{"op":"call","type":"i64","target":"width","arguments":[
	     {"op":"constant","type":"i64","value":"42"},{"op":"constant","type":"i64","value":"-2"}]}}]}
	]}`
	module, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	code, err := EmitExecutable(module, BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// @invariant(p1 >= -2)", "// @invariant(p1 < p0)"} {
		if !strings.Contains(string(code), want) {
			t.Fatalf("missing %q in C++", want)
		}
	}
	if !module.NeedsSourceKoichiro() {
		t.Fatal("relation lost the Koichiro requirement")
	}
	for _, tc := range []struct{ original, replacement, diagnostic string }{
		{`"upper":"last"`, `"upper":"missing"`, "unknown parameter"},
		{`"upper":"last"`, `"upper":"first"`, "distinct parameters"},
		{`"first":"-2"`, `"first":"-2147483649"`, "signed 32-bit decimal integer"},
		{`"type":"i64","value":"42"`, `"type":"const-int","value":"18446744073709551615"`, "outside i64"},
		{`"body":[{"op":"return","value":{"op":"variable"`,
			`"body":[{"op":"assign","name":"last","value":{"op":"constant","type":"i64","value":"1"}},{"op":"return","value":{"op":"variable"`,
			"relation parameter last must not be reassigned"},
	} {
		_, err := Decode([]byte(strings.Replace(input, tc.original, tc.replacement, 1)))
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("expected %q, got %v", tc.diagnostic, err)
		}
	}
}
