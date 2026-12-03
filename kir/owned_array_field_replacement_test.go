package kir

import (
	"strings"
	"testing"
)

func ownedArrayFieldModule(op string) Module {
	array := DynamicArrayType(OwnedScalarType(TypeU32))
	record := RecordType([]RecordField{{"items", array}})
	initial := Expression{Op: "dynamic-new", Type: array, Arguments: []Expression{ownedNew(effectConstant(7))}}
	ctor := Expression{Op: "record-new", Type: record, Fields: []string{"items"}, Arguments: []Expression{initial}}
	incoming := ownedVar("incoming", array)
	write := Statement{Op: op, Name: "r", Type: record, Value: &incoming}
	if op == "record-set" {
		write.Fields = []string{"items"}
	} else {
		write.Path = []ValueStep{{Field: "items"}}
	}
	field := Expression{Op: "record-field", Type: array, Name: "items", Arguments: []Expression{ownedVar("r", record)}}
	clone := Expression{Op: "dynamic-box-clone", Type: array, Arguments: []Expression{field}}
	return Module{Version: Version, Memory: MemoryHosted, Name: "array_fields", Entry: "entry", Functions: []Function{
		{Name: "Swap", Symbol: "swap", Parameters: []Value{{Name: "r", Type: record, NoConsume: true}, {Name: "incoming", Type: array}}, Result: TypeVoid, Body: []Statement{write}},
		{Name: "Entry", Symbol: "entry", Result: TypeU32, ExportC: true, Body: []Statement{ownedDeclare("r", ctor), ownedDeclare("incoming", clone), ownedDiscard(ownedCall("swap", TypeVoid, ownedVar("r", record), incoming)), ownedReturn(effectConstant(42))}},
	}}
}
func TestOwnedArrayFieldReplacement(t *testing.T) {
	for _, op := range []string{"record-set", "value-set"} {
		t.Run(op, func(t *testing.T) {
			m := ownedArrayFieldModule(op)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			f := decoded.Functions[0]
			if f.Parameters[0].Ownership != OwnershipBorrowMut || f.Parameters[1].Ownership != OwnershipConsume {
				t.Fatal("lost array field contracts")
			}
			cpp, err := EmitCPP(decoded)
			if err != nil || !strings.Contains(string(cpp), "= std::move(kir_replacement)") {
				t.Fatal("array move replacement", err)
			}
			for _, tc := range []struct {
				name, want string
				change     func(*Module)
			}{
				{"borrowed input", "cannot be consumed", func(m *Module) { m.Functions[0].Parameters[1].Ownership = OwnershipBorrow }},
				{"readonly receiver", "read-only borrow", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipBorrow }},
				{"partial owner field", "partial moves", func(m *Module) {
					v := Expression{Op: "record-field", Type: m.Functions[0].Parameters[1].Type, Name: "items", Arguments: []Expression{ownedVar("r", m.Functions[0].Parameters[0].Type)}}
					m.Functions[0].Body[0].Value = &v
				}},
				{"input reuse", "used after consume", func(m *Module) {
					v := Expression{Op: "dynamic-len", Type: TypeI64, Arguments: []Expression{ownedVar("incoming", m.Functions[0].Parameters[1].Type)}}
					m.Functions[0].Body = append(m.Functions[0].Body, ownedDeclare("count", v))
				}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					m := ownedArrayFieldModule(op)
					tc.change(&m)
					if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("got %v, want %s", err, tc.want)
					}
				})
			}
		})
	}
}
