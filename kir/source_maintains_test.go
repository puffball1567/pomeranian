package kir

import (
	"strings"
	"testing"
)

func TestSourceMaintainsKIR(t *testing.T) {
	const input = `{"version":2,"name":"maintains","entry":"result","functions":[
	  {"name":"adjust","symbol":"adjust","result":"i64",
	   "parameters":[{"name":"n","type":"i64","ownership":"value"}],"parameterMinimums":{"n":"2"},
	   "body":[{"op":"assign","name":"n","type":"i64","maintainsInvariant":true,"value":{"op":"constant","type":"i64","value":"42"}},
	           {"op":"return","value":{"op":"variable","type":"i64","name":"n"}}]},
	  {"name":"result","symbol":"result","result":"i64","exportC":true,
	   "body":[{"op":"return","value":{"op":"call","type":"i64","target":"adjust","arguments":[
	     {"op":"constant","type":"i64","value":"2"}]}}]}
	]}`
	module, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !module.NeedsSourceKoichiro() || !strings.Contains(string(cpp), "p0 = 42LL; // @maintains\n") {
		t.Fatal("KIR lost the assignment contract or verification requirement")
	}
	for _, tc := range []struct{ previous, next, diagnostic string }{
		{`"parameterMinimums":{"n":"2"},`, "", "requires a fixed-width integer parameter with a constant lower bound"},
		{`"op":"assign","name":"n"`, `"op":"declare","name":"local"`, "requires a simple assignment"},
		{`"op":"constant","type":"i64","value":"42"`, `"op":"variable","type":"i64","name":"n"`, "source n is reassigned"},
		{`"type":"i64","value":"42"`, `"type":"const-int","value":"18446744073709551615"`, "outside i64"},
	} {
		_, err := Decode([]byte(strings.Replace(input, tc.previous, tc.next, 1)))
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("expected %q, got %v", tc.diagnostic, err)
		}
	}
}
