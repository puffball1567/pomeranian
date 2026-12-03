package kir

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenericRecordSignaturesAndTransport(t *testing.T) {
	p := ParameterType("T")
	record := RecordType([]RecordField{{"value", p}})
	nested := RecordType([]RecordField{{"nested", record}, {"rows", ArrayType(2, record)}})
	for _, constraint := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "Copy", Symbol: "copy_record", Result: nested, TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}, Parameters: []Value{{Name: "input", Type: nested}}, Body: []Statement{ownedReturn(ownedVar("input", nested))}}
		m := testRecordModule()
		m.Functions = append(m.Functions, f)
		data, _, err := Encode(m)
		if (err == nil) != (constraint != "any") {
			t.Fatal(constraint, err)
		}
		if constraint == "any" {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("unstable generic record transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		eq := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{ownedVar("a", nested), ownedVar("b", nested)}}
		if !validBinaryForFunction(f, eq) {
			t.Fatal("proved recursive equality rejected", constraint)
		}
		f.TypeParameters[0].Constraint = "any"
		if validBinaryForFunction(f, eq) {
			t.Fatal("unproved recursive equality accepted")
		}
	}
	f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: "comparable"}}}
	for _, leaf := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64)} {
		f.Result = RecordType([]RecordField{{"value", p}, {"other", leaf}})
		if genericCopyValueType(f, f.Result) {
			t.Fatal("ownership or unsupported leaf hidden in generic record", leaf)
		}
	}
}

func TestCPPStructuralRecordFamilies(t *testing.T) {
	p := ParameterType("T")
	generic := RecordType([]RecordField{{"a", p}, {"b", ArrayType(2, p)}})
	concrete := substituteType(generic, map[string]Type{"T": TypeI64})
	other := RecordType([]RecordField{{"a", TypeBool}, {"b", TypeString}})
	distinct := RecordType([]RecordField{{"a", TypeI64}, {"c", ArrayType(2, TypeI64)}})
	if cppRecordBaseName(generic) != cppRecordBaseName(concrete) || cppRecordBaseName(concrete) != cppRecordBaseName(other) || cppRecordBaseName(distinct) == cppRecordBaseName(concrete) {
		t.Fatal("record families must depend on exact canonical field names")
	}
	if cppRecordName(generic) == cppRecordName(concrete) || !strings.Contains(cppRecordName(generic), "<T, std::array<T, 2>>") {
		t.Fatal("record field types must remain template arguments")
	}
	m := testRecordModule()
	for i, typ := range []Type{generic, concrete, other, distinct} {
		f := Function{Name: "Copy" + string(rune('A'+i)), Symbol: "copy" + string(rune('a'+i)), Result: typ, Parameters: []Value{{Name: "a", Type: typ}}, Body: []Statement{ownedReturn(ownedVar("a", typ))}}
		if i == 0 {
			f.TypeParameters = []TypeParameter{{Name: "T", Constraint: "comparable"}}
		}
		m.Functions = append(m.Functions, f)
	}
	text := emitCPPRecords(moduleRecordTypes(m))
	base := strings.TrimPrefix(cppRecordBaseName(generic), "kir_records::")
	if strings.Count(text, "struct "+base+" {") != 1 {
		t.Fatal("a structural family must be emitted once")
	}
	if cppLibraryRecordName(concrete) == cppLibraryRecordName(other) || strings.Contains(cppLibraryType(concrete, "sample"), "<") {
		t.Fatal("public record ABI names changed to private template families")
	}
}
