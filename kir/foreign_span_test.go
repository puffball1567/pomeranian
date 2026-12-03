package kir

import (
	"bytes"
	"testing"
)

func spanModule() Module {
	m := nestedArrayForeignModule()
	for i := range m.Functions {
		if m.Functions[i].Symbol == "nested_change" {
			f := m.Functions[i].ForeignCPP
			f.ParameterPassing = []string{"const-span", "value"}
			f.NoEscape = true
		}
	}
	return m
}
func TestForeignSpanContract(t *testing.T) {
	m := spanModule()
	data, summary, e := Encode(m)
	if e != nil {
		t.Fatal(e)
	}
	decoded, e := Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	again, other, e := Encode(decoded)
	if e != nil || !bytes.Equal(data, again) || summary != other {
		t.Fatal("span contract lost")
	}
	cpp, e := EmitCPP(decoded)
	if e != nil {
		t.Fatal(e)
	}
	for _, part := range []string{"#include <span>", "std::span<const std::array<std::uint32_t, 3>>", "p0.data(), p0.size()"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, edit := range []func(*ForeignCPP){
		func(f *ForeignCPP) { f.NoEscape = false },
		func(f *ForeignCPP) { f.ParameterPassing = []string{"value", "const-span"} },
		func(f *ForeignCPP) { f.ParameterPassing = []string{"span", "value"} },
	} {
		m := spanModule()
		for i := range m.Functions {
			if m.Functions[i].Symbol == "nested_change" {
				edit(m.Functions[i].ForeignCPP)
			}
		}
		if e := Validate(m); e == nil {
			t.Fatal("invalid span contract accepted")
		}
	}
	plain, e := EmitCPP(foreignModule())
	if e != nil || bytes.Contains(plain, []byte("#include <span>")) {
		t.Fatal("span dependency leaked to value-only calls")
	}
}
