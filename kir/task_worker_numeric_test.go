package kir

import (
	"bytes"
	"strings"
	"testing"
)

func numericWorkerModule(e Expression, operand Type) Module {

	body := []Statement{}
	functions := []Function{}
	value := e
	if _, ok := RecordInfo(e.Type); ok {
		functions = append(functions, Function{Name: "Copy", Symbol: "copy", Parameters: []Value{{Name: "r", Type: e.Type}}, Result: e.Type, Body: []Statement{ownedReturn(ownedVar("r", e.Type))}})
		body = append(body, ownedDeclare("r", e), ownedDeclare("copy", ownedCall("copy", e.Type, ownedVar("r", e.Type))))
		fields, _ := RecordInfo(e.Type)
		value = Expression{Op: "record-field", Type: fields[1].Type, Name: "value", Arguments: []Expression{ownedVar("copy", e.Type)}}
	}
	if isFloating(value.Type) {
		target := TypeU64
		if value.Type == TypeF32 {
			target = TypeU32
		}
		value = Expression{Op: "bit-cast", Type: target, Arguments: []Expression{value}}
	}
	if value.Type == TypeBool {
		value = Expression{Op: "select", Type: TypeU64, Arguments: []Expression{value, {Op: "constant", Type: TypeU64, Value: "1"}, {Op: "constant", Type: TypeU64, Value: "0"}}}
	} else if value.Type != TypeU64 {
		value = Expression{Op: "convert", Type: TypeU64, Target: string(TypeU64), Arguments: []Expression{value}}
	}
	body = append(body, ownedReturn(value))
	functions = append(functions, Function{Name: "Work", Symbol: "work", Parameters: []Value{{Name: "a", Type: operand}}, Result: TypeU64, Body: body})
	text := "3"
	if isFloating(operand) {
		text = "3.25"
	}
	start := Expression{Op: "task-start", Type: TaskType(TypeU64), Arguments: []Expression{callableRef("work", []Type{operand}, TypeU64), {Op: "constant", Type: operand, Value: text}}}
	join := Expression{Op: "task-join", Type: channelSnapshot(TypeU64), Arguments: []Expression{ownedVar("job", start.Type)}}
	functions = append(functions, Function{Name: "Result", Symbol: "entry", ExportC: true, Result: TypeU64, Body: []Statement{ownedDeclare("job", start), ownedDeclare("joined", join), ownedReturn(Expression{Op: "record-field", Type: TypeU64, Name: "value", Arguments: []Expression{ownedVar("joined", join.Type)}})}})
	return Module{Version: Version, Name: "numeric_workers", Memory: MemoryHosted, Entry: "entry", Functions: functions}
}
func TestTaskWorkerNumericTransport(t *testing.T) {
	type input struct {
		e       Expression
		operand Type
	}
	var cases []input
	for _, typ := range []Type{TypeF32, TypeF64} {
		for _, op := range []string{"abs", "floor", "ceil", "trunc", "round"} {
			cases = append(cases, input{Expression{Op: "float-math", Operator: op, Type: typ, Arguments: []Expression{ownedVar("a", typ)}}, typ})
		}
		for _, to := range ownedTestTypes {
			if to == TypeBool {
				continue
			}
			cases = append(cases, input{Expression{Op: "float-to-integer", Type: integerSafeResultType(to), Arguments: []Expression{ownedVar("a", typ)}}, typ})
		}
	}
	for _, typ := range []Type{TypeI32, TypeU64} {
		args := []Expression{ownedVar("a", typ), {Op: "constant", Type: typ, Value: "2"}}
		for _, op := range []string{"checked-add", "checked-sub", "checked-mul", "integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs", "integer-midpoint", "integer-try-gcd", "integer-try-lcm", "integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned"} {
			if strings.HasPrefix(op, "integer-align") || op == "integer-is-aligned" || op == "integer-bit-ceil-checked" {
				if typ != TypeU64 {
					continue
				}
			}
			result := typ
			arity := 2
			switch {
			case strings.HasPrefix(op, "checked-"):
				result = checkedArithmeticType(typ)
			case integerSafeMode(op) >= 0:
				if integerSafeMode(op) >= 2 {
					arity = 1
				}
				if integerSafeMode(op) < 4 {
					result = integerSafeResultType(typ)
				}
			case op == "integer-try-gcd" || op == "integer-try-lcm" || op == "integer-align-up" || op == "integer-align-down":
				result = integerSafeResultType(typ)
			case op == "integer-bit-ceil-checked":
				result = integerSafeResultType(typ)
				arity = 1
			case op == "integer-is-aligned":
				result = TypeBool
			}
			cases = append(cases, input{Expression{Op: op, Type: result, Arguments: args[:arity]}, typ})
		}
		for _, op := range []string{"integer-convert-checked", "integer-convert-saturating"} {
			result := TypeU8
			if op == "integer-convert-checked" {
				result = integerSafeResultType(TypeU8)
			}
			cases = append(cases, input{Expression{Op: op, Type: result, Arguments: args[:1]}, typ})
		}
	}
	for i, c := range cases {
		m := numericWorkerModule(c.e, c.operand)
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(i, c.e.Op, err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("numeric worker transport", err)
		}
		if _, err := EmitCPP(n); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%d typed numeric worker/snapshot transport modules", len(cases))
}
func TestTaskWorkerSnapshotBoundaries(t *testing.T) {
	for _, typ := range []Type{RecordType([]RecordField{{"overflow", TypeBool}, {"value", TypeString}}), RecordType([]RecordField{{"ok", TypeBool}, {"value", OwnedScalarType(TypeI64)}}), RecordType([]RecordField{{"ok", TypeBool}, {"value", ChannelType(TypeU64)}}), RecordType([]RecordField{{"ok", TypeBool}, {"tag", TypeI64}, {"value", ScalarRefType(TypeI64)}})} {
		if taskData(typ) {
			t.Fatal("unsupported worker data shape", typ)
		}
	}
	for _, op := range []string{"owned-new", "record-field", "runtime-assert", "task-start", "intrinsic", "array-new", "string-len", "indirect-call"} {
		if taskWorkerNumericOperation(op) {
			t.Fatal("non-numeric operation in numeric allowlist", op)
		}
	}
}
