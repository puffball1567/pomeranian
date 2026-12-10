package kir

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSourceFunctionContractsInTransportedKIR(t *testing.T) {
	const transport = `{
	  "version":2, "name":"contracts", "entry":"result", "memory":"hosted",
	  "functions":[
	    {"name":"get", "symbol":"get", "result":"i64", "mustUseResult":true,
	     "parameterMinimums":{"n":"2"}, "parameters":[{"name":"n", "type":"i64", "ownership":"value"}],
	     "body":[{"op":"return","value":{"op":"variable","type":"i64","name":"n"}}]},
	    {"name":"result", "symbol":"result", "result":"i64", "noSourceThrow":true, "exportC":true,
	     "body":[{"op":"return","value":{"op":"call","type":"i64","target":"get",
	      "arguments":[{"op":"constant","type":"i64","value":"42"}]}}]}
	  ]}`
	var m Module
	if err := json.Unmarshal([]byte(transport), &m); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// @must_use\n// @invariant(p0 >= 2)", "[[nodiscard]]", "result() noexcept"} {
		if !strings.Contains(string(cpp), want) {
			t.Fatalf("missing generated contract %q", want)
		}
	}
	if !m.NeedsSourceKoichiro() {
		t.Fatal("KIR lost its verification requirement")
	}
	for _, tc := range []struct{ previous, next, diagnostic string }{
		{`"n":"2"`, `"other":"2"`, "@invariant names an unknown parameter"},
		{`"n":"2"`, `"n":"2)\n// @unsafe"`, "@invariant lower bound"},
		{`"mustUseResult":true`, `"mustUseResult":true,"exportC":true`, "@invariant requires a private"},
		{`"noSourceThrow":true`, `"noSourceThrow":true,"throws":true`, "@nothrow function can propagate"},
	} {
		m = Module{}
		if err := json.Unmarshal([]byte(strings.Replace(transport, tc.previous, tc.next, 1)), &m); err != nil {
			t.Fatal(err)
		}
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("expected %q, got %v", tc.diagnostic, err)
		}
	}
}
