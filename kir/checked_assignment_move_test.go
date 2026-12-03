package kir

import (
	"strings"
	"testing"
)

func TestCPPCheckedAssignmentMoves(t *testing.T) {
	vector := DynamicArrayType(TypeString)
	fixed := ArrayType(2, TypeString)
	table := MapType(TypeI64, TypeString)
	index := ownedVar("index", TypeI64)
	word := ownedVar("word", TypeString)
	byteValue := ownedVar("byte_value", TypeU8)
	for _, tc := range []struct {
		op, field string
		receiver  Type
		result    Type
		operands  []Expression
	}{
		{"dynamic-write", "value", vector, dynamicArrayResult(vector), []Expression{index, word}},
		{"dynamic-insert", "value", vector, dynamicArrayResult(vector), []Expression{index, word}},
		{"dynamic-insert-all", "value", vector, dynamicArrayResult(vector), []Expression{index, ownedVar("word", vector)}},
		{"dynamic-erase-range", "value", vector, dynamicRangeEditResult("dynamic-erase-range", vector), []Expression{index, index}},
		{"dynamic-extract-range", "rest", vector, dynamicRangeEditResult("dynamic-extract-range", vector), []Expression{index, index}},
		{"dynamic-replace-range", "value", vector, dynamicRangeEditResult("dynamic-replace-range", vector), []Expression{index, index, ownedVar("word", vector)}},
		{"dynamic-exchange-range", "rest", vector, dynamicRangeEditResult("dynamic-exchange-range", vector), []Expression{index, index, ownedVar("word", vector)}},
		{"array-write", "value", fixed, dynamicArrayResult(fixed), []Expression{index, word}},
		{"sequence-with", "value", vector, dynamicArrayResult(vector), []Expression{index, word}},
		{"sequence-with", "value", TypeString, dynamicArrayResult(TypeString), []Expression{index, byteValue}},
		{"sequence-write", "value", TypeString, dynamicArrayResult(TypeString), []Expression{index, byteValue}},
		{"dynamic-pop", "rest", vector, dynamicExtractResult(TypeString), nil},
		{"dynamic-shift", "rest", vector, dynamicExtractResult(TypeString), nil},
		{"dynamic-remove", "rest", vector, dynamicExtractResult(TypeString), []Expression{index}},
		{"map-insert-if-absent", "value", table, mapGetResult(table), []Expression{index, word}},
		{"map-replace", "value", table, mapGetResult(table), []Expression{index, word}},
		{"map-exchange", "value", table, mapExchangeResult(table, TypeString), []Expression{index, word}},
		{"map-take", "rest", table, RecordType([]RecordField{
			{Name: "ok", Type: TypeBool}, {Name: "rest", Type: table}, {Name: "value", Type: TypeString},
		}), []Expression{index}},
	} {
		t.Run(tc.op+"/"+string(tc.receiver), func(t *testing.T) {
			self := ownedVar("current", tc.receiver)
			edit := Expression{Op: tc.op, Type: tc.result, Arguments: append([]Expression{self}, tc.operands...)}
			project := Expression{Op: "record-field", Name: tc.field, Type: tc.receiver, Arguments: []Expression{edit}}
			s := Statement{Op: "assign", Name: self.Name, Value: &project}
			bindings := map[string]string{self.Name: "l0", "index": "l1", "word": "l2", "byte_value": "l3"}
			if got := cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name]; got != "std::move(l0)" || bindings[self.Name] != "l0" {
				t.Fatal("missed transfer or changed source bindings", got)
			}
			count := 0
			code, err := emitCPPStatements(Function{}, []Statement{s}, bindings, map[string]Type{self.Name: tc.receiver}, nil, &count, 1, nil, cppContractProof{})
			if err != nil || !strings.Contains(code, "l0 = ") || strings.Count(code, "std::move(l0)") != 1 {
				t.Fatal("incorrect C++ assignment", err, code)
			}
			fn := Function{Parameters: []Value{{Name: self.Name, Ownership: OwnershipBorrowMut}}}
			if cppCheckedAssignmentBindings(s, fn, bindings)[self.Name] != "l0" {
				t.Fatal("borrowed receiver moved")
			}
			s.Name = "other"
			if cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name] != "l0" {
				t.Fatal("different destination moved")
			}
			s.Name = self.Name
			project.Name = "ok"
			if cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name] != "l0" {
				t.Fatal("wrong projection moved")
			}
			if len(tc.operands) == 0 {
				return
			}
			project.Name = tc.field
			for _, operand := range []Expression{
				{Op: "call", Type: TypeI64, Target: "unknown"},
				{Op: "array-len", Type: TypeI64, Arguments: []Expression{self}},
			} {
				project.Arguments[0].Arguments[1] = operand
				if cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name] != "l0" {
					t.Fatal("moved before an observation or effect", operand.Op)
				}
			}
			if tc.op == "dynamic-replace-range" || tc.op == "dynamic-exchange-range" {
				project.Arguments[0].Arguments[1] = index
				project.Arguments[0].Arguments[3] = self
				if cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name] != "l0" {
					t.Fatal("moved a receiver also used as the replacement segment")
				}
				project.Arguments[0].Arguments[3] = Expression{Op: "array-new", Type: ArrayType(1, TypeString), Arguments: []Expression{word}}
				if cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name] != "std::move(l0)" {
					t.Fatal("copied a receiver with a read-only fixed segment")
				}
				project.Arguments[0].Arguments[3].Arguments[0] = Expression{Op: "call", Type: TypeString, Target: "unknown"}
				if cppCheckedAssignmentBindings(s, Function{}, bindings)[self.Name] != "l0" {
					t.Fatal("moved before evaluating an effectful segment item")
				}
			}
		})
	}
}
