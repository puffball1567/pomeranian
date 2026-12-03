package kir

import (
	"strings"
	"testing"
)

func TestSourceMaintainsRelationKIR(t *testing.T) {
	const input = `{"version":1,"name":"ordered","entry":"result","functions":[
	  {"name":"close","symbol":"close","result":"i64",
	   "parameters":[{"name":"first","type":"i64","ownership":"value"},{"name":"last","type":"i64","ownership":"value"}],
	   "parameterOrders":{"first":{"upper":"last"}},
	   "body":[{"op":"assign","name":"first","type":"i64","maintainsInvariant":true,
		    "value":{"op":"variable","name":"last","type":"i64"}},
	   {"op":"return","value":{"op":"variable","name":"first","type":"i64"}}]},
	  {"name":"result","symbol":"result","result":"i64","exportC":true,
	   "body":[{"op":"return","value":{"op":"call","type":"i64","target":"close","arguments":[
	     {"op":"constant","type":"i64","value":"1"},{"op":"constant","type":"i64","value":"42"}]}}]}
	]}`
	module, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	code, err := EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// @invariant(p0 <= p1)", "p0 = p1; // @maintains", "return kir_cast<std::int64_t>(p0);"} {
		if !strings.Contains(string(code), want) {
			t.Fatalf("missing %q in C++", want)
		}
	}
	for _, tc := range []struct{ previous, next, diagnostic string }{
		{`"maintainsInvariant":true,`, "", "requires @maintains on its assignment"},
		{`"op":"assign","name":"first"`, `"op":"assign","name":"last"`, "must not be reassigned because it bounds another parameter"},
	} {
		_, err := Decode([]byte(strings.Replace(input, tc.previous, tc.next, 1)))
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("expected %q, got %v", tc.diagnostic, err)
		}
	}
}
