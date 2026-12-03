package kir

import (
	"bytes"
	"testing"
)

func TestForeignSpanResultContract(t *testing.T) {
	for _, mode := range []string{"array-span-copy", "array-span-fixed-copy"} {
		for _, typ := range []Type{ArrayType(0, TypeU8), ArrayType(2, TypeI64), ArrayType(2, ArrayType(3, TypeString))} {
			m := foreignModule()
			f := &m.Functions[1]
			f.Result = typ
			f.ForeignCPP.ResultPassing = mode
			f.ForeignCPP.ResultLifetime = "until-copy"
			f.ForeignCPP.Effects = "pure"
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
				t.Fatal("span contract lost")
			}
			cpp, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{"#include <span>", "#include <cstddef>", "std::span<const ", "kir_copy[i] = kir_view[i];"} {
				if !bytes.Contains(cpp, []byte(part)) {
					t.Fatalf("missing %s", part)
				}
			}
			if bytes.Contains(cpp, []byte("if (kir_view.size() !=")) != (mode == "array-span-copy") {
				t.Fatal("wrong length guard")
			}
			if foreignStatefulFunctions(functionMap(m))[f.Symbol] != (mode == "array-span-copy") {
				t.Fatal("incorrect trap effects")
			}
			f.ForeignCPP.ResultLifetime = ""
			if Validate(m) == nil {
				t.Fatal("missing lifetime accepted")
			}
			f.ForeignCPP.ResultLifetime = "until-copy"
			f.Result = TypeString
			if Validate(m) == nil {
				t.Fatal("non-array accepted")
			}
		}
	}
}
