package kir

import (
	"bytes"
	"testing"
)

func TestForeignStringParameterContract(t *testing.T) {
	for _, mode := range []string{"string-value", "string-const-ref"} {
		t.Run(mode, func(t *testing.T) {
			makeModule := func() Module {
				m := stringViewModule()
				f := &m.Functions[1]
				f.ForeignCPP.ParameterPassing[0] = mode
				f.ForeignCPP.NoEscape = mode != "string-value"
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
				t.Fatal("string argument contract lost")
			}
			cpp, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(err)
			}
			signature := "(*)(const std::string&, std::int8_t) noexcept"
			if mode == "string-value" {
				signature = "(*)(std::string, std::int8_t) noexcept"
			}
			if !bytes.Contains(cpp, []byte(signature)) {
				t.Fatal("missing exact native signature")
			}
			moved := bytes.Contains(cpp, []byte("return kir_target(std::move(p0), p1);"))
			if moved != (mode == "string-value") {
				t.Fatal("incorrect snapshot move")
			}
			for _, edit := range []func(*Function){
				func(f *Function) { f.ForeignCPP.NoEscape = !f.ForeignCPP.NoEscape },
				func(f *Function) { f.Parameters[0].Type = TypeU64 },
				func(f *Function) { f.Parameters[0].Type = ArrayType(2, TypeString) },
				func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
				func(f *Function) { f.ForeignCPP.ParameterPassing[0] = "string-ref" },
			} {
				bad := makeModule()
				edit(&bad.Functions[1])
				if err := Validate(bad); err == nil {
					t.Fatal("invalid string argument accepted")
				}
			}
		})
	}
}
