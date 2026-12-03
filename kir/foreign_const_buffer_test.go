package kir

import (
	"bytes"
	"testing"
)

func TestForeignConstBufferContract(t *testing.T) {
	for _, n := range []uint64{0, 2} {
		m := foreignModule()
		f := &m.Functions[1]
		f.Parameters = []Value{{Name: "a", Type: ArrayType(n, TypeU8)}, {Name: "bias", Type: TypeU32}, {Name: "b", Type: ArrayType(2, TypeU64)}}
		f.ForeignCPP.ParameterPassing = []string{"const-buffer", "value", "const-buffer"}
		f.ForeignCPP.NoEscape = true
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
		ptr := "p0.data()"
		if n == 0 {
			ptr = "nullptr"
		}
		for _, part := range []string{"#include <cstddef>", "(*)(const std::uint8_t*, std::size_t, std::uint32_t, const std::uint64_t*, std::size_t) noexcept", "return kir_target(" + ptr + ", p0.size(), p1, p2.data(), p2.size());"} {
			if !bytes.Contains(cpp, []byte(part)) {
				t.Fatalf("missing %s", part)
			}
		}
		f.ForeignCPP.NoEscape = false
		if err := Validate(m); err == nil {
			t.Fatal("escaping buffer accepted")
		}
	}
	for _, typ := range []Type{TypeU64, TypeString, ArrayType(2, TypeString), ArrayType(2, ArrayType(2, TypeU8))} {
		m := foreignModule()
		f := &m.Functions[1]
		f.Parameters[0].Type = typ
		f.ForeignCPP.ParameterPassing = []string{"const-buffer", "value"}
		f.ForeignCPP.NoEscape = true
		if err := Validate(m); err == nil {
			t.Fatal("invalid buffer element type")
		}
	}
}
