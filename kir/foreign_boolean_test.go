package kir

import (
	"bytes"
	"strings"
	"testing"
)

func checkBooleanContract(t *testing.T, m Module, nativeResult Type) {
	t.Helper()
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
		t.Fatal("boolean contract roundtrip", err)
	}
	cpp, err := EmitCPP(d)
	if err != nil || !strings.Contains(string(cpp), "using kir_target_type = "+cppType(nativeResult)+" (*)(") {
		t.Fatal("boolean native result", err)
	}
}

func TestForeignBooleanInOut(t *testing.T) {
	count := 0
	for _, mode := range inoutStatusModes {
		base := foreignInOutBaseMode(mode)
		values := []Type{TypeBool}
		if foreignInOutBufferMode(mode) || foreignInOutSpanMode(mode) {
			values = []Type{ArrayType(0, TypeBool), ArrayType(3, TypeBool), ArrayType(4095, TypeBool)}
		}
		for _, value := range values {
			for _, status := range []Type{TypeVoid, TypeI32, TypeBool} {
				m := inoutModule("cpp", base, value)
				if status != TypeVoid {
					m = inoutStatusModule("cpp", mode, value, status)
				}
				checkBooleanContract(t, m, status)
				m.Functions[1].ForeignCPP.LanguageLinkage = "c"
				if Validate(m) == nil {
					t.Fatal("C boolean mutation accepted", mode)
				}
				count++
			}
		}
		if len(values) > 1 {
			checkBooleanContract(t, inoutModule("cpp", base, ArrayType(4096, TypeBool)), TypeVoid)
			for _, status := range []Type{TypeI32, TypeBool} {
				if Validate(inoutStatusModule("cpp", mode, ArrayType(4096, TypeBool), status)) == nil {
					t.Fatal("status capacity exceeded")
				}
			}
		}
		// Boolean status also composes with all previously supported integer leaves.
		for _, leaf := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			value := leaf
			if foreignInOutBufferMode(mode) || foreignInOutSpanMode(mode) {
				value = ArrayType(3, leaf)
			}
			checkBooleanContract(t, inoutStatusModule("cpp", mode, value, TypeBool), TypeBool)
			count++
		}
	}
	if count != 107 {
		t.Fatal(count)
	}
	t.Log("107 Boolean inout/status contracts plus five plain capacity boundaries")
}

func booleanFieldsModule(mode string, status Type) Module {
	value := RecordType([]RecordField{{"ready", TypeBool}, {"code", TypeU8}, {"mask", ArrayType(3, TypeBool)}})
	m := outResultModule("cpp", mode, value)
	f := &m.Functions[1]
	if mode == "out-fields-status" {
		f.Result = statusRecord(status, value)
	}
	f.ForeignCPP.OutputFields = []string{"mask", "ready", "code"}
	f.ForeignCPP.OutputPassing = []string{"buffer", "reference", "pointer"}
	return m
}

func TestForeignBooleanOutputs(t *testing.T) {
	count := 0
	for _, base := range []string{"out-value", "out-buffer"} {
		values := []Type{TypeBool}
		if base == "out-buffer" {
			values = []Type{ArrayType(0, TypeBool), ArrayType(3, TypeBool), ArrayType(4095, TypeBool)}
		}
		for _, value := range values {
			for _, status := range []Type{TypeVoid, TypeI32, TypeBool} {
				mode, result := base, value
				if status != TypeVoid {
					mode += "-status"
					result = statusRecord(status, value)
				}
				m := outResultModule("cpp", mode, result)
				checkBooleanContract(t, m, status)
				m.Functions[1].ForeignCPP.LanguageLinkage = "c"
				if Validate(m) == nil {
					t.Fatal("C Boolean output accepted")
				}
				count++
			}
		}
		for _, leaf := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
			value := leaf
			if base == "out-buffer" {
				value = ArrayType(3, leaf)
			}
			m := outResultModule("cpp", base+"-status", statusRecord(TypeBool, value))
			checkBooleanContract(t, m, TypeBool)
			m.Functions[1].ForeignCPP.LanguageLinkage = "c"
			if Validate(m) == nil {
				t.Fatal("C Boolean status accepted")
			}
			count++
		}
	}
	for _, status := range []Type{TypeVoid, TypeI32, TypeBool} {
		mode := "out-fields"
		if status != TypeVoid {
			mode += "-status"
		}
		m := booleanFieldsModule(mode, status)
		checkBooleanContract(t, m, status)
		cpp, _ := EmitCPP(m)
		if !strings.Contains(string(cpp), "bool*, std::size_t, bool&, std::uint8_t*") {
			t.Fatal("wrong Boolean output field types")
		}
		m.Functions[1].ForeignCPP.LanguageLinkage = "c"
		if Validate(m) == nil {
			t.Fatal("C Boolean output fields accepted")
		}
		count++
	}
	if count != 31 {
		t.Fatal(count)
	}
	checkBooleanContract(t, outResultModule("cpp", "out-buffer", ArrayType(4096, TypeBool)), TypeVoid)
	for _, status := range []Type{TypeI32, TypeBool} {
		if Validate(outResultModule("cpp", "out-buffer-status", statusRecord(status, ArrayType(4096, TypeBool)))) == nil {
			t.Fatal("output status capacity exceeded")
		}
	}
	t.Log("31 Boolean output/status/field contracts plus one plain capacity boundary")
}
