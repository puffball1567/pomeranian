package kir

import (
	"bytes"
	"strings"
	"testing"
)

func pointerOptionType(value Type) Type {
	return RecordType([]RecordField{{Name: "present", Type: TypeBool}, {Name: "value", Type: value}})
}

func TestForeignOptionalPointerContracts(t *testing.T) {
	count := 0
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"value-pointer-copy", "value-const-pointer-copy", "optional-value-pointer-copy", "optional-value-const-pointer-copy", "optional-array-pointer-copy", "optional-array-const-pointer-copy"} {
			shape, _ := foreignPointerMode(mode)
			for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
				extents := []uint64{1}
				if shape.array {
					extents = []uint64{0, 3, 4095}
				}
				for _, n := range extents {
					m := pointerResultModule(linkage, mode, n, typ)
					f := &m.Functions[1]
					value := typ
					if shape.array {
						value = ArrayType(n, typ)
					}
					f.Result = value
					if shape.optional {
						f.Result = pointerOptionType(value)
					}
					data, summary, err := Encode(m)
					if err != nil {
						t.Fatal(err)
					}
					d, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, other, err := Encode(d)
					if err != nil || summary != other || !bytes.Equal(data, again) {
						t.Fatal("pointer shape roundtrip", err)
					}
					cpp, err := EmitCPP(d)
					if err != nil {
						t.Fatal(err)
					}
					text := string(cpp)
					if strings.Contains(text, "if (kir_pointer == nullptr) kir_trap();") == shape.optional {
						t.Fatal("wrong null policy")
					}
					if shape.optional && (!strings.Contains(text, "if (kir_pointer == nullptr) return kir_copy;") || !strings.Contains(text, "kir_copy."+recordSlot(0)+" = true;")) {
						t.Fatal("missing presence branch")
					}
					if foreignStatefulFunctions(functionMap(m))[f.Symbol] == shape.optional {
						t.Fatal("wrong pointer effect")
					}
					if shape.array && n == 0 && strings.Contains(text, "kir_pointer[i]") {
						t.Fatal("empty pointer accessed")
					}
					if !shape.array && !strings.Contains(text, "= *kir_pointer;") {
						t.Fatal("scalar not copied")
					}
					count++
				}
			}
		}
	}
	if count != 160 {
		t.Fatal(count)
	}
}

func TestForeignOptionalPointerRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for name, result := range map[string]Type{
			"missing record":   ArrayType(3, TypeU8),
			"missing flag":     RecordType([]RecordField{{"value", ArrayType(3, TypeU8)}}),
			"integer flag":     RecordType([]RecordField{{"present", TypeU8}, {"value", ArrayType(3, TypeU8)}}),
			"wrong flag":       RecordType([]RecordField{{"ok", TypeBool}, {"value", ArrayType(3, TypeU8)}}),
			"extra field":      RecordType([]RecordField{{"present", TypeBool}, {"value", ArrayType(3, TypeU8)}, {"status", TypeI32}}),
			"oversized":        pointerOptionType(ArrayType(4096, TypeU8)),
			"nested":           pointerOptionType(ArrayType(2, ArrayType(2, TypeU8))),
			"boolean elements": pointerOptionType(ArrayType(2, TypeBool)),
			"scalar payload":   pointerOptionType(TypeU8),
		} {
			t.Run(linkage+"/"+name, func(t *testing.T) {
				m := pointerResultModule(linkage, "optional-array-pointer-copy", 3, TypeU8)
				m.Functions[1].Result = result
				if Validate(m) == nil {
					t.Fatal("bad optional shape accepted")
				}
			})
		}
		for _, mode := range []string{"value-pointer-copy", "value-const-pointer-copy", "optional-value-pointer-copy", "optional-value-const-pointer-copy"} {
			for _, bad := range []Type{TypeBool, TypeString, ArrayType(1, TypeU8)} {
				m := pointerResultModule(linkage, mode, 1, TypeU8)
				f := &m.Functions[1]
				f.Result = bad
				shape, _ := foreignPointerMode(mode)
				if shape.optional {
					f.Result = pointerOptionType(bad)
				}
				if Validate(m) == nil {
					t.Fatal("noninteger scalar accepted")
				}
			}
		}
		for _, mode := range []string{"optional-array-pointer-copy", "optional-array-const-pointer-copy", "optional-value-pointer-copy", "optional-value-const-pointer-copy"} {
			m := pointerResultModule(linkage, mode, 3, TypeU8)
			f := &m.Functions[1]
			value := TypeU8
			shape, _ := foreignPointerMode(mode)
			if shape.array {
				value = ArrayType(3, TypeU8)
			}
			f.Result = pointerOptionType(value)
			f.ForeignCPP.ResultLifetime = ""
			if Validate(m) == nil {
				t.Fatal("missing optional lifetime accepted")
			}
		}
	}
}
