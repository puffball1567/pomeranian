package kir

import (
	"strings"
	"testing"
)

func TestFixedWidthParameterMinimums(t *testing.T) {
	for _, tc := range []struct {
		typ            Type
		limit, invalid string
	}{
		{TypeI8, "-128", "-129"},
		{TypeI16, "-32768", "32768"},
		{TypeI32, "-2147483648", "2147483648"},
		{TypeI64, "-2147483648", "-2147483649"},
		{TypeU8, "255", "-1"},
		{TypeU16, "65535", "65536"},
		{TypeU32, "4294967295", "4294967296"},
	} {
		t.Run(string(tc.typ), func(t *testing.T) {
			p := Value{Name: "value", Type: tc.typ, Ownership: OwnershipValue}
			if err := validateParameterMinimum(p, tc.limit); err != nil {
				t.Fatal(err)
			}
			if err := validateParameterMinimum(p, tc.invalid); err == nil {
				t.Fatalf("accepted out-of-range bound %s", tc.invalid)
			}
		})
	}
}

func TestFixedWidthContractLiteralBeforeCoercion(t *testing.T) {
	const input = `{"version":2,"name":"narrow","entry":"result","functions":[
	  {"name":"limit","symbol":"limit","result":"i8",
	   "parameters":[{"name":"n","type":"i8","ownership":"value"}],
	   "parameterMinimums":{"n":"-128"},
	   "body":[{"op":"return","value":{"op":"variable","type":"i8","name":"n"}}]},
	  {"name":"result","symbol":"result","result":"i8","exportC":true,
	   "body":[{"op":"return","value":{"op":"call","type":"i8","target":"limit","arguments":[
	     {"op":"constant","type":"const-int","value":"127"}]}}]}]}`
	module, err := Decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(module)
	if err != nil || !strings.Contains(string(cpp), "limit(static_cast<std::int8_t>(127LL))") {
		t.Fatalf("typed argument did not reach C++: %v", err)
	}
	_, err = Decode([]byte(strings.Replace(input, `"value":"127"`, `"value":"128"`, 1)))
	if err == nil || !strings.Contains(err.Error(), "outside i8") {
		t.Fatalf("argument overflow did not fail: %v", err)
	}
}
