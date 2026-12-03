package kir

import (
	"bytes"
	"strings"
	"testing"
)

func ownedMergeOverride(name string, value Expression) Expression {
	return Expression{Op: "record-new", Type: RecordType([]RecordField{{name, value.Type}}), Fields: []string{name}, Arguments: []Expression{value}}
}

func TestOwnedRecordMergeTransport(t *testing.T) {
	for _, element := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		owner := OwnedScalarType(element)
		typ := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}})
		payload := Expression{Op: "constant", Type: element, Value: "1"}
		if element == TypeBool {
			payload.Value = "true"
		}
		ctor := Expression{Op: "record-new", Type: typ, Fields: []string{"owner", "tag"}, Arguments: []Expression{{Op: "owned-new", Type: owner, Arguments: []Expression{payload}}, {Op: "constant", Type: TypeI64, Value: "2"}}}
		for _, replacement := range []Expression{
			ownedMergeOverride("tag", Expression{Op: "constant", Type: TypeI64, Value: "42"}),
			ownedMergeOverride("owner", Expression{Op: "owned-new", Type: OwnedScalarType(TypeU8), Arguments: []Expression{{Op: "constant", Type: TypeU8, Value: "255"}}}),
			ownedMergeOverride("owner", Expression{Op: "constant", Type: TypeI64, Value: "42"}),
		} {
			fields, _ := RecordInfo(replacement.Type)
			resultType := typ
			result := element
			if fields[0].Name == "owner" {
				resultType = RecordType([]RecordField{fields[0], {"tag", TypeI64}})
				result = TypeI64
				if isOwnedScalar(fields[0].Type) {
					result = TypeU8
				}
			}
			merge := Expression{Op: "record-merge", Type: resultType, Arguments: []Expression{ownedVar("r", typ), replacement}}
			_, field, _ := RecordFieldInfo(resultType, "owner")
			read := projectedField(merge, "owner", field)
			if isOwnedScalar(field) {
				read = Expression{Op: "owned-read", Type: result, Arguments: []Expression{read}}
			}
			m := Module{Version: Version, Name: "owner_spread", Memory: MemoryHosted, Entry: "entry", Functions: []Function{{Name: "Entry", Symbol: "entry", Result: result, ExportC: true, Body: []Statement{ownedDeclare("r", ctor), ownedReturn(read)}}}}
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(element, replacement.Type, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := Encode(decoded)
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("unstable owner spread transport", err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestOwnedRecordMergeFlow(t *testing.T) {
	owner := OwnedScalarType(TypeI64)
	typ := RecordType([]RecordField{{"owner", owner}, {"tag", TypeI64}})
	r := ownedVar("r", typ)
	metadata := ownedMergeOverride("before", projectedField(r, "tag", TypeI64))
	for _, tc := range []struct {
		name   string
		args   []Expression
		mode   OwnershipMode
		reject bool
	}{
		{"whole variable", []Expression{r}, OwnershipValue, false},
		{"snapshot before consume", []Expression{metadata, r}, OwnershipValue, false},
		{"read after consume", []Expression{r, metadata}, OwnershipValue, true},
		{"duplicate consumption", []Expression{r, r}, OwnershipValue, true},
		{"borrowed source", []Expression{r}, OwnershipBorrow, true},
		{"mutable borrowed source", []Expression{r}, OwnershipBorrowMut, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := []RecordField{{"owner", owner}, {"tag", TypeI64}}
			if len(tc.args) == 2 && tc.name != "duplicate consumption" {
				fields = append(fields, RecordField{"before", TypeI64})
			}
			e := Expression{Op: "record-merge", Type: RecordType(fields), Arguments: tc.args}
			if err := validateRecordMerge(e); err != nil {
				t.Fatal(err)
			}
			flow := ownershipFlow{types: map[string]Type{"r": typ}, modes: map[string]OwnershipMode{"r": tc.mode}, moved: map[string]bool{}, readOnly: map[string]bool{"r": true}, references: map[string]referenceOrigins{}}
			err := validateOwnershipValue(e, &flow, nil)
			if (err != nil) != tc.reject {
				t.Fatal("whole spread ownership", err)
			}
			if !tc.reject && !flow.moved["r"] {
				t.Fatal("spread source was not consumed")
			}
		})
	}
}

func TestOwnedRecordMergeInferenceAndEmission(t *testing.T) {
	m := ownedRecordModule()
	typ := m.Functions[0].Parameters[0].Type
	r := ownedVar("r", typ)
	e := Expression{Op: "record-merge", Type: typ, Arguments: []Expression{r}}
	m.Functions[1].Body = []Statement{ownedReturn(e)}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	if InferOwnership(m).Functions[1].Parameters[0].Ownership != OwnershipConsume {
		t.Fatal("spread parameter was not inferred consuming")
	}
	code := emitCPPOwnedRecordMerge(e, []string{"resource"})
	if strings.Count(code, "std::move(resource)") != 1 || strings.Contains(code, "kir_merge_result{}") || !strings.Contains(code, "std::move(kir_spread_0.F") {
		t.Fatal("whole snapshots must directly initialize final fields", code)
	}
	bad := Expression{Op: "record-merge", Type: typ, Arguments: []Expression{{Op: "record-field", Type: typ}}}
	if validateRecordMerge(bad) == nil {
		t.Fatal("partial record owner accepted")
	}
}
