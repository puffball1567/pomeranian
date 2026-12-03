package kir

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func outFieldsModule(linkage, mode string, first, second Type) Module {
	value := RecordType([]RecordField{{"zeta", first}, {"alpha", second}})
	result := value
	if mode == "out-fields-status" {
		result = statusRecord(TypeI32, value)
	}
	m := outResultModule(linkage, mode, result)
	m.Functions[1].ForeignCPP.OutputFields = []string{"zeta", "alpha"}
	return m
}

func TestForeignOutFieldsContract(t *testing.T) {
	integers := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}
	for _, linkage := range []string{"c", "cpp"} {
		for _, mode := range []string{"out-fields", "out-fields-status"} {
			for _, first := range integers {
				for _, second := range integers {
					m := outFieldsModule(linkage, mode, first, second)
					data, summary, err := Encode(m)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, other, err := Encode(decoded)
					if err != nil || summary != other || !bytes.Equal(data, again) {
						t.Fatal("fields contract changed")
					}
					cpp, err := EmitCPP(decoded)
					if err != nil {
						t.Fatal(err)
					}
					for _, part := range []string{cppType(first) + "*, " + cppType(second) + "*", "&kir_output." + recordSlot(1) + ", &kir_output." + recordSlot(0)} {
						if !strings.Contains(string(cpp), part) {
							t.Fatalf("missing ordered output: %s", part)
						}
					}
				}
			}
		}
	}
	for _, n := range []int{1, 64} {
		m := outFieldsModule("c", "out-fields", TypeI32, TypeU64)
		var fields []RecordField
		var order []string
		for i := 0; i < n; i++ {
			name := fmt.Sprintf("f%d", i)
			fields = append(fields, RecordField{name, TypeU8})
			order = append(order, name)
		}
		m.Functions[1].Result = RecordType(fields)
		m.Functions[1].ForeignCPP.OutputFields = order
		if _, err := EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("256 linkage/mode/field-type combinations preserve explicit native order")
}

func TestForeignOutFieldsRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for name, edit := range map[string]func(*Function){
			"missing order":    func(f *Function) { f.ForeignCPP.OutputFields = nil },
			"incomplete order": func(f *Function) { f.ForeignCPP.OutputFields = []string{"alpha"} },
			"duplicate":        func(f *Function) { f.ForeignCPP.OutputFields = []string{"alpha", "alpha"} },
			"unknown field":    func(f *Function) { f.ForeignCPP.OutputFields = []string{"alpha", "other"} },
			"field path":       func(f *Function) { f.ForeignCPP.OutputFields = []string{"alpha", "value.zeta"} },
			"nonrecord":        func(f *Function) { f.Result = TypeU8 },
			"empty":            func(f *Function) { f.Result = RecordType(nil); f.ForeignCPP.OutputFields = nil },
			"boolean":          func(f *Function) { f.Result = RecordType([]RecordField{{"alpha", TypeBool}, {"zeta", TypeU8}}) },
			"array": func(f *Function) {
				f.Result = RecordType([]RecordField{{"alpha", ArrayType(2, TypeU8)}, {"zeta", TypeU8}})
			},
			"nested": func(f *Function) {
				f.Result = RecordType([]RecordField{{"alpha", statusRecord(TypeI32, TypeU8)}, {"zeta", TypeU8}})
			},
			"too many": func(f *Function) {
				var fields []RecordField
				f.ForeignCPP.OutputFields = nil
				for i := 0; i < 65; i++ {
					name := fmt.Sprintf("f%d", i)
					fields = append(fields, RecordField{name, TypeU8})
					f.ForeignCPP.OutputFields = append(f.ForeignCPP.OutputFields, name)
				}
				f.Result = RecordType(fields)
			},
			"escaping":         func(f *Function) { f.ForeignCPP.NoEscape = false },
			"lifetime":         func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
			"throwing":         func(f *Function) { f.ForeignCPP.NoThrow = false },
			"wrong mode":       func(f *Function) { f.ForeignCPP.ResultPassing = "out-value"; f.Result = TypeU8 },
			"implicit ABI":     func(f *Function) { f.ForeignCPP.ResultPassing = "" },
			"malformed status": func(f *Function) { f.ForeignCPP.ResultPassing = "out-fields-status" },
			"scalar status value": func(f *Function) {
				f.ForeignCPP.ResultPassing = "out-fields-status"
				f.Result = statusRecord(TypeI32, TypeU8)
			},
			"boolean status": func(f *Function) {
				f.ForeignCPP.ResultPassing = "out-fields-status"
				f.Result = statusRecord(TypeBool, f.Result)
			},
		} {
			if linkage == "cpp" && (name == "boolean" || name == "boolean status") {
				continue
			}
			t.Run(linkage+"/"+name, func(t *testing.T) {
				m := outFieldsModule(linkage, "out-fields", TypeI32, TypeU64)
				edit(&m.Functions[1])
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("invalid field contract accepted")
				}
			})
		}
	}
}
