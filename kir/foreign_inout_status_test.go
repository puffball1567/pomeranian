package kir

import (
	"bytes"
	"strings"
	"testing"
)

var inoutStatusModes = []string{"inout-value-status", "inout-buffer-status", "inout-buffer-uncounted-status", "inout-ref-status", "inout-array-ref-status", "inout-span-status", "inout-span-fixed-status"}

func inoutStatusModule(linkage, mode string, value, status Type) Module {
	m := inoutModule(linkage, mode, value)
	m.Functions[1].Result = statusRecord(status, value)
	return m
}

func TestForeignInOutStatusContracts(t *testing.T) {
	count := 0
	integers := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range inoutStatusModes {
			if linkage == "c" && (foreignInOutReferenceMode(mode) || foreignInOutSpanMode(mode)) {
				continue
			}
			for _, status := range integers {
				for _, leaf := range integers {
					value := leaf
					if foreignInOutBufferMode(mode) || foreignInOutSpanMode(mode) {
						value = ArrayType(3, leaf)
					}
					m := inoutStatusModule(linkage, mode, value, status)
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
						t.Fatal("status roundtrip", err)
					}
					cpp, err := EmitCPP(d)
					if err != nil {
						t.Fatal(err)
					}
					for _, want := range []string{"using kir_target_type = " + cppType(status) + " (*)(", cppType(value) + " kir_inout = p0;", "const auto kir_status = kir_target(", "return " + cppType(m.Functions[1].Result) + "{kir_status, kir_inout};"} {
						if !strings.Contains(string(cpp), want) {
							t.Fatal("missing", want)
						}
					}
					if foreignInOutBaseMode(mode) == "inout-buffer" && (!strings.Contains(string(cpp), "std::size_t") || !strings.Contains(string(cpp), "kir_inout.size()")) {
						t.Fatal("missing counted buffer expansion")
					}
					count++
				}
			}
		}
	}
	if count != 640 {
		t.Fatal(count)
	}
	t.Log("640 exact status/output/linkage/mode contracts roundtrip and emit")
}

func TestForeignInOutStatusOwningShapes(t *testing.T) {
	for _, mode := range inoutStatusModes {
		values := []Type{ArrayType(0, TypeU8), ArrayType(4095, TypeU8)}
		switch foreignInOutBaseMode(mode) {
		case "inout-value":
			values = []Type{TypeU8}
		case "inout-ref":
			values = []Type{TypeString}
		case "inout-array-ref":
			values = append(values, ArrayType(3, TypeString))
		case "inout-span", "inout-span-fixed":
			values = append(values, ArrayType(3, TypeBool), ArrayType(3, TypeString), ArrayType(2, ArrayType(2, TypeString)), ArrayType(0, ArrayType(4095, TypeU8)))
		}
		for _, value := range values {
			cpp, err := EmitCPP(inoutStatusModule("cpp", mode, value, TypeI32))
			if err != nil {
				t.Fatal(mode, value, err)
			}
			if !strings.Contains(string(cpp), cppType(value)+" kir_inout = p0;") {
				t.Fatal("wrong copy type")
			}
		}
		if foreignInOutBufferMode(mode) || foreignInOutSpanMode(mode) {
			if Validate(inoutStatusModule("cpp", mode, ArrayType(4096, TypeU8), TypeI32)) == nil {
				t.Fatal("status shape budget exceeded")
			}
		}
	}
}

func TestForeignInOutStatusRejections(t *testing.T) {
	for _, mode := range inoutStatusModes {
		value := TypeU8
		if foreignInOutBufferMode(mode) || foreignInOutSpanMode(mode) {
			value = ArrayType(3, TypeU8)
		}
		for name, edit := range map[string]func(*Function){
			"plain result":  func(f *Function) { f.Result = value },
			"missing field": func(f *Function) { f.Result = RecordType([]RecordField{{"status", TypeI32}}) },
			"wrong field":   func(f *Function) { f.Result = RecordType([]RecordField{{"code", TypeI32}, {"value", value}}) },
			"extra field": func(f *Function) {
				f.Result = RecordType([]RecordField{{"status", TypeI32}, {"value", value}, {"other", TypeU8}})
			},
			"string status":    func(f *Function) { f.Result = statusRecord(TypeString, value) },
			"array status":     func(f *Function) { f.Result = statusRecord(ArrayType(2, TypeU8), value) },
			"mismatched input": func(f *Function) { f.Parameters[0].Type = TypeU16 },
			"borrow":           func(f *Function) { f.Parameters[0].Ownership = OwnershipBorrow },
			"missing input":    func(f *Function) { f.Parameters = nil },
			"escape":           func(f *Function) { f.ForeignCPP.NoEscape = false },
			"throw":            func(f *Function) { f.ForeignCPP.NoThrow = false },
			"lifetime":         func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
			"passing":          func(f *Function) { f.ForeignCPP.ParameterPassing = []string{"const-ref"} },
			"outputs":          func(f *Function) { f.ForeignCPP.OutputFields = []string{"value"} },
			"output passing":   func(f *Function) { f.ForeignCPP.OutputPassing = []string{"pointer"} },
			"unknown suffix":   func(f *Function) { f.ForeignCPP.ResultPassing += "-ignored" },
			"permutation":      func(f *Function) { f.ForeignCPP.NativeArgumentOrder = []int{0, 0} },
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				m := inoutStatusModule("cpp", mode, value, TypeI32)
				edit(&m.Functions[1])
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("bad status adapter accepted")
				}
			})
		}
		if foreignInOutReferenceMode(mode) || foreignInOutSpanMode(mode) {
			if Validate(inoutStatusModule("c", mode, value, TypeI32)) == nil {
				t.Fatal("C reference/span accepted")
			}
		}
	}
	for _, mode := range []string{"inout-span-status", "inout-span-fixed-status"} {
		for _, value := range []Type{ArrayType(2048, ArrayType(2, TypeU8)), ArrayType(0, ArrayType(4096, TypeU8)), ArrayType(2, RecordType([]RecordField{{"x", TypeU8}}))} {
			if Validate(inoutStatusModule("cpp", mode, value, TypeI32)) == nil {
				t.Fatal("invalid nested status shape")
			}
		}
	}
}
