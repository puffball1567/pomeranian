package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestForeignInOutVariants(t *testing.T) {
	type shape struct {
		mode, want, native string
		typ                Type
	}
	count := 0
	for _, linkage := range []string{"c", "cpp"} {
		for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			shapes := []shape{
				{"inout-buffer-uncounted", "kir_target(nullptr);", cppType(element) + "*", ArrayType(0, element)},
				{"inout-buffer-uncounted", "kir_target(kir_inout.data());", cppType(element) + "*", ArrayType(3, element)},
				{"inout-buffer-uncounted", "kir_target(kir_inout.data());", cppType(element) + "*", ArrayType(4096, element)},
			}
			if linkage == "cpp" {
				shapes = append(shapes, shape{"inout-ref", "kir_target(kir_inout);", cppType(element) + "&", element})
				for _, n := range []uint64{0, 3, 4096} {
					typ := ArrayType(n, element)
					shapes = append(shapes, shape{"inout-array-ref", "kir_target(kir_inout);", cppType(typ) + "&", typ})
				}
			}
			for _, shape := range shapes {
				m := inoutModule(linkage, shape.mode, shape.typ)
				data, _, err := Encode(m)
				if err != nil {
					t.Fatal(err)
				}
				d, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, _, err := Encode(d)
				if err != nil || !bytes.Equal(data, again) {
					t.Fatal("inout variant roundtrip", err)
				}
				cpp, err := EmitCPP(d)
				if err != nil {
					t.Fatal(err)
				}
				text := string(cpp)
				for _, want := range []string{cppType(shape.typ) + " kir_inout = p0;", shape.want, "return kir_inout;", "using kir_target_type = void (*)(" + shape.native + ")"} {
					if !strings.Contains(text, want) {
						t.Fatalf("%s/%s/%s missing %s", linkage, shape.mode, shape.typ, want)
					}
				}
				count++
			}
		}
	}
	if count != 80 {
		t.Fatal(count)
	}
}

func TestForeignInOutVariantRejections(t *testing.T) {
	for _, mode := range []string{"inout-ref", "inout-array-ref"} {
		typ := TypeU8
		if mode == "inout-array-ref" {
			typ = ArrayType(3, TypeU8)
		}
		if Validate(inoutModule("c", mode, typ)) == nil {
			t.Fatal("C mutable reference accepted")
		}
	}
	for _, linkage := range []string{"c", "cpp"} {
		modes := []string{"inout-buffer-uncounted"}
		if linkage == "cpp" {
			modes = append(modes, "inout-ref", "inout-array-ref")
		}
		for _, mode := range modes {
			typ := TypeU8
			if foreignInOutBufferMode(mode) {
				typ = ArrayType(3, TypeU8)
			}
			for name, edit := range map[string]func(*Function){
				"wrong result":     func(f *Function) { f.Result = TypeU16 },
				"missing noescape": func(f *Function) { f.ForeignCPP.NoEscape = false },
				"borrowed input":   func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
				"result lifetime":  func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
				"wrong passing":    func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"const-ref"} },
				"throwing":         func(f *Function) { f.ForeignCPP.NoThrow = false },
			} {
				m := inoutModule(linkage, mode, typ)
				edit(&m.Functions[1])
				if Validate(m) == nil {
					t.Fatalf("accepted %s/%s/%s", linkage, mode, name)
				}
			}
			badTypes := []Type{TypeBool, ArrayType(4097, TypeU8), ArrayType(2, TypeBool), ArrayType(2, ArrayType(2, TypeU8))}
			if mode != "inout-ref" {
				badTypes = append(badTypes, TypeString)
			}
			for _, bad := range badTypes {
				if linkage == "cpp" && (mode == "inout-ref" && bad == TypeBool || mode != "inout-ref" && bad == ArrayType(2, TypeBool)) {
					continue
				}
				m := inoutModule(linkage, mode, bad)
				if Validate(m) == nil {
					t.Fatalf("accepted %s/%s/%s", linkage, mode, bad)
				}
			}
			m := inoutModule(linkage, mode, typ)
			f := &m.Functions[1]
			f.Parameters = append(f.Parameters, Value{Name: "bias", Type: TypeU8})
			f.ForeignCPP.NativeArgumentOrder = []int{1, 0}
			cpp, err := EmitCPP(m)
			if err != nil || !strings.Contains(string(cpp), "kir_target(p1, ") {
				t.Fatal("inout variant order", err)
			}
			f.ForeignCPP.NativeArgumentOrder = []int{0, 0}
			if Validate(m) == nil {
				t.Fatal("duplicate native order accepted")
			}
		}
	}
}
