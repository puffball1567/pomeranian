package kir

import (
	"bytes"
	"testing"
)

func TestForeignStringBufferContract(t *testing.T) {
	makeModule := func() Module {
		m := stringViewModule()
		m.Functions[1].ForeignCPP.ParameterPassing[0] = "string-buffer"
		return m
	}
	m := makeModule()
	data, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || summary != other {
		t.Fatal("buffer contract lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"#include <cstddef>", "(*)(const char*, std::size_t, std::int8_t) noexcept", "return kir_target(p0.empty() ? nullptr : p0.data(), p0.size(), p1);"} {
		if !bytes.Contains(cpp, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, edit := range []func(*Function){
		func(f *Function) { f.ForeignCPP.NoEscape = false },
		func(f *Function) { f.Parameters[0].Type = TypeU64 },
		func(f *Function) { f.Parameters[0].Type = ArrayType(2, TypeU8) },
		func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
	} {
		bad := makeModule()
		edit(&bad.Functions[1])
		if Validate(bad) == nil {
			t.Fatal("invalid string buffer accepted")
		}
	}
}
