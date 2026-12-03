package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestForeignOptionalArrayInputContracts(t *testing.T) {
	count := 0
	for _, linkage := range []string{"c", "cpp"} {
		for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			for _, mode := range []string{"optional-array-const-pointer", "optional-array-const-buffer"} {
				for _, n := range []uint64{0, 3, 4095} {
					m := pointerParameterModule(linkage, mode, pointerOptionType(ArrayType(n, element)))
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
						t.Fatal("optional array contract roundtrip", err)
					}
					cpp, err := EmitCPP(decoded)
					if err != nil {
						t.Fatal(err)
					}
					source := string(cpp)
					signature := "(*)(const " + cppType(element) + "*"
					if mode == "optional-array-const-buffer" {
						signature += ", std::size_t"
					}
					if !strings.Contains(source, signature+")") {
						t.Fatal("incorrect native signature")
					}
					if n == 0 {
						if !strings.Contains(source, "kir_empty_p0{};") || !strings.Contains(source, "(p0.F0 ? &kir_empty_p0 : nullptr)") {
							t.Fatal("missing nonnull present-empty sentinel")
						}
					} else if !strings.Contains(source, "(p0.F0 ? p0.F1.data() : nullptr)") {
						t.Fatal("missing nullable array pointer")
					}
					if mode == "optional-array-const-buffer" && !strings.Contains(source, "(p0.F0 ? p0.F1.size() : std::size_t{0})") {
						t.Fatal("missing presence-controlled element count")
					}
					count++
				}
			}
		}
	}
	if count != 96 {
		t.Fatal(count)
	}
}

func TestForeignOptionalArrayInputRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"optional-array-const-pointer", "optional-array-const-buffer"} {
			for _, bad := range []Type{
				TypeU8, ArrayType(3, TypeU8), pointerOptionType(TypeU8), pointerOptionType(ArrayType(1, TypeBool)),
				pointerOptionType(ArrayType(1, TypeString)), pointerOptionType(ArrayType(2, ArrayType(2, TypeU8))),
				pointerOptionType(ArrayType(4096, TypeU8)),
				RecordType([]RecordField{{"present", TypeU8}, {"value", ArrayType(3, TypeU8)}}),
				RecordType([]RecordField{{"found", TypeBool}, {"value", ArrayType(3, TypeU8)}}),
				RecordType([]RecordField{{"present", TypeBool}, {"value", ArrayType(3, TypeU8)}, {"extra", TypeU8}}),
			} {
				if Validate(pointerParameterModule(linkage, mode, bad)) == nil {
					t.Fatalf("accepted %s/%s/%s", linkage, mode, bad)
				}
			}
			m := pointerParameterModule(linkage, mode, pointerOptionType(ArrayType(3, TypeU8)))
			m.Functions[1].ForeignCPP.NoEscape = false
			if Validate(m) == nil {
				t.Fatal("missing noEscape accepted")
			}
			m.Functions[1].ForeignCPP.NoEscape = true
			m.Functions[1].Parameters[0].Ownership = OwnershipBorrow
			if Validate(m) == nil {
				t.Fatal("caller borrow accepted")
			}
		}
	}
}

func TestForeignOptionalArrayInputComposition(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		m := pointerParameterModule(linkage, "optional-array-const-pointer", pointerOptionType(ArrayType(0, TypeU8)))
		f := &m.Functions[1]
		f.Result = pointerOptionType(ArrayType(0, TypeU8))
		f.ForeignCPP.ResultPassing = "optional-array-const-pointer-copy"
		f.ForeignCPP.ResultLifetime = "until-copy"
		cpp, err := EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "const auto kir_pointer = kir_target((p0.F0 ? &kir_empty_p0 : nullptr));") {
			t.Fatal("present-empty result copy", err)
		}
		f.Parameters[0].Type = pointerOptionType(ArrayType(3, TypeU8))
		f.ForeignCPP.ParameterPassing = []string{"optional-array-const-buffer"}
		f.Result = TypeU8
		f.ForeignCPP.ResultPassing = "out-value"
		f.ForeignCPP.ResultLifetime = ""
		f.ForeignCPP.NativeArgumentOrder = []int{2, 1, 0}
		cpp, err = EmitCPP(m)
		if err != nil || !strings.Contains(string(cpp), "(*)(std::uint8_t*, std::size_t, const std::uint8_t*)") {
			t.Fatal("counted output-first signature", err)
		}
	}
}
