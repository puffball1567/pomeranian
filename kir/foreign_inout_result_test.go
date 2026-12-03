package kir

import (
	"bytes"
	"strings"
	"testing"
)

func inoutModule(linkage, mode string, typ Type) Module {
	m := foreignModule()
	f := &m.Functions[1]
	f.Parameters = []Value{{Name: "input", Type: typ}}
	f.Result = typ
	f.ForeignCPP.Header = "inout.h"
	f.ForeignCPP.Symbol = "mutate"
	f.ForeignCPP.LanguageLinkage = linkage
	f.ForeignCPP.ResultPassing = mode
	f.ForeignCPP.NoEscape = true
	return m
}

func TestForeignInOutContracts(t *testing.T) {
	count := 0
	for _, linkage := range []string{"c", "cpp"} {
		for _, element := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			for _, shape := range []struct {
				mode string
				typ  Type
				want string
			}{
				{"inout-value", element, "kir_target(&kir_inout);"},
				{"inout-buffer", ArrayType(0, element), "kir_target(nullptr, kir_inout.size());"},
				{"inout-buffer", ArrayType(3, element), "kir_target(kir_inout.data(), kir_inout.size());"},
				{"inout-buffer", ArrayType(4096, element), "kir_target(kir_inout.data(), kir_inout.size());"},
			} {
				m := inoutModule(linkage, shape.mode, shape.typ)
				data, summary, err := Encode(m)
				if err != nil {
					t.Fatal(err)
				}
				d, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				again, other, err := Encode(d)
				if err != nil || !bytes.Equal(data, again) || summary != other {
					t.Fatal("inout roundtrip", err)
				}
				cpp, err := EmitCPP(d)
				if err != nil {
					t.Fatal(err)
				}
				text := string(cpp)
				if !strings.Contains(text, cppType(shape.typ)+" kir_inout = p0;") || !strings.Contains(text, shape.want) || !strings.Contains(text, "return kir_inout;") {
					t.Fatal("missing local copy/mutation", err)
				}
				pointer := cppType(element) + "*"
				if shape.mode == "inout-buffer" {
					pointer += ", std::size_t"
				}
				if !strings.Contains(text, "using kir_target_type = void (*)("+pointer+")") {
					t.Fatal("wrong native inout type")
				}
				count++
			}
		}
	}
	if count != 64 {
		t.Fatal(count)
	}
}

func TestForeignInOutRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"inout-value", "inout-buffer"} {
			typ := TypeU8
			if mode == "inout-buffer" {
				typ = ArrayType(3, TypeU8)
			}
			for name, edit := range map[string]func(*Function){
				"missing input":    func(f *Function) { f.Parameters = nil },
				"wrong result":     func(f *Function) { f.Result = TypeU16 },
				"missing noescape": func(f *Function) { f.ForeignCPP.NoEscape = false },
				"borrowed input":   func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
				"result lifetime":  func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
				"wrong passing":    func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"const-ref"} },
				"throwing":         func(f *Function) { f.ForeignCPP.NoThrow = false },
				"output fields":    func(f *Function) { f.ForeignCPP.OutputFields = []string{"value"} },
			} {
				m := inoutModule(linkage, mode, typ)
				edit(&m.Functions[1])
				if Validate(m) == nil {
					t.Fatalf("accepted %s/%s/%s", linkage, mode, name)
				}
			}
		}
		for _, bad := range []Type{TypeBool, TypeString, ArrayType(2, TypeU8)} {
			if linkage == "cpp" && bad == TypeBool {
				continue
			}
			if Validate(inoutModule(linkage, "inout-value", bad)) == nil {
				t.Fatal("invalid scalar accepted")
			}
		}
		for _, bad := range []Type{TypeU8, ArrayType(4097, TypeU8), ArrayType(2, TypeBool), ArrayType(2, ArrayType(2, TypeU8))} {
			if linkage == "cpp" && bad == ArrayType(2, TypeBool) {
				continue
			}
			if Validate(inoutModule(linkage, "inout-buffer", bad)) == nil {
				t.Fatal("invalid buffer accepted")
			}
		}
	}
}

func TestForeignInOutNativeOrder(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"inout-value", "inout-buffer"} {
			typ := TypeU8
			if mode == "inout-buffer" {
				typ = ArrayType(3, TypeU8)
			}
			m := inoutModule(linkage, mode, typ)
			f := &m.Functions[1]
			f.Parameters = append(f.Parameters, Value{Name: "bias", Type: TypeU8})
			f.ForeignCPP.ParameterPassing = []string{"value", "value"}
			f.ForeignCPP.NativeArgumentOrder = []int{1, 0}
			if mode == "inout-buffer" {
				f.ForeignCPP.NativeArgumentOrder = []int{2, 0, 1}
			}
			cpp, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			want := "kir_target(p1, &kir_inout)"
			if mode == "inout-buffer" {
				want = "kir_target(p1, kir_inout.data(), kir_inout.size())"
			}
			if !strings.Contains(string(cpp), want) {
				t.Fatal("native argument order changed")
			}
			f.ForeignCPP.NativeArgumentOrder = []int{0, 0}
			if Validate(m) == nil {
				t.Fatal("duplicate argument order accepted")
			}
		}
	}
}
