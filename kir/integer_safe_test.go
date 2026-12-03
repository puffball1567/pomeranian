package kir

import (
	"strings"
	"testing"
)

var integerSafeOps = []string{"integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs"}

func TestIntegerSafeContracts(t *testing.T) {
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		for _, op := range integerSafeOps {
			e := Expression{Op: op, Type: typ, Arguments: []Expression{{Op: "variable", Name: "a", Type: typ}}}
			if integerSafeMode(op) < 2 {
				e.Arguments = append(e.Arguments, Expression{Op: "variable", Name: "b", Type: typ})
			}
			if integerSafeMode(op) < 4 {
				e.Type = integerSafeResultType(typ)
			}
			f := Function{Name: "Safe", Symbol: "safe", Result: e.Type, Parameters: []Value{{Name: "a", Type: typ}, {Name: "b", Type: typ}}, Body: []Statement{ownedReturn(e)}}
			if err := validateIntegerSafe(f, e); err != nil {
				t.Fatal(err)
			}
			m := testRecordModule()
			m.Functions = append(m.Functions, f)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = EmitCPP(m); err != nil {
				t.Fatal(err)
			}
			for _, change := range []func(*Expression){
				func(e *Expression) { e.Op = "integer-unknown" }, func(e *Expression) { e.Name = "extra" }, func(e *Expression) { e.Target = "extra" }, func(e *Expression) { e.Value = "1" }, func(e *Expression) { e.Operator = "/" }, func(e *Expression) { e.Intrinsic = "extra" }, func(e *Expression) { e.Fields = []string{"ok"} }, func(e *Expression) { e.TypeArguments = []Type{typ} }, func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeBool },
				func(e *Expression) { e.Arguments = []Expression{{Op: "string-literal", Type: TypeString}} },
				func(e *Expression) { e.Arguments = append(append([]Expression{}, e.Arguments...), e.Arguments[0]) },
			} {
				bad := e
				change(&bad)
				if validateIntegerSafe(f, bad) == nil {
					t.Fatal("malformed safe operation accepted", bad)
				}
			}
		}
	}
	for _, constraint := range []string{"integer", "signedInteger", "unsignedInteger", "", "comparable", "number", "floating"} {
		typ := Type("parameter:T")
		f := Function{TypeParameters: []TypeParameter{{Name: "T", Constraint: constraint}}}
		for _, op := range integerSafeOps {
			e := Expression{Op: op, Type: typ, Arguments: []Expression{{Op: "variable", Type: typ}}}
			if integerSafeMode(op) < 2 {
				e.Arguments = append(e.Arguments, e.Arguments[0])
			}
			if integerSafeMode(op) < 4 {
				e.Type = integerSafeResultType(typ)
			}
			if (validateIntegerSafe(f, e) == nil) != integerParameterConstraint(constraint) {
				t.Fatal("constraint mismatch", constraint, op)
			}
		}
	}
}

func TestIntegerSafeStagingAndPrelude(t *testing.T) {
	e := Expression{Op: "integer-try-div", Type: integerSafeResultType(TypeI64), Arguments: []Expression{{Op: "call", Type: TypeI64}, {Op: "call", Type: TypeI64}}}
	code := emitCPPIntegerSafe(e, []string{"Left()", "Right()"})
	if !strings.Contains(code, "const std::int64_t kir_integer_left = Left();") || !strings.Contains(code, "const std::int64_t kir_integer_right = Right();") {
		t.Fatal("native operand types can diverge from KIR", code)
	}
	if strings.Count(code, "Left()") != 1 || strings.Count(code, "Right()") != 1 || strings.Index(code, "Left()") > strings.Index(code, "Right()") || needsCPPSequencing(e, map[string]bool{}) {
		t.Fatal(code)
	}
	if cppReadOnlyOperand(e) {
		t.Fatal("calls treated as read-only")
	}
	e.Arguments = []Expression{{Op: "variable", Type: TypeI64}, {Op: "constant", Type: TypeI64, Value: "1"}}
	if !cppReadOnlyOperand(e) {
		t.Fatal("pure scalar operation treated as mutating")
	}
	m := testRecordModule()
	codeBytes, err := EmitCPP(m)
	if err != nil || strings.Contains(string(codeBytes), "kir_integer_safe") {
		t.Fatal("unused helper", err)
	}
	m.Functions = append(m.Functions, Function{Name: "Safe", Symbol: "safe", Result: e.Type, Parameters: []Value{{Name: "a", Type: TypeI64}}, Body: []Statement{ownedReturn(Expression{Op: e.Op, Type: e.Type, Arguments: []Expression{{Op: "variable", Type: TypeI64, Name: "a"}, {Op: "constant", Type: TypeI64, Value: "0"}}})}})
	codeBytes, err = EmitCPP(m)
	if err != nil || !strings.Contains(string(codeBytes), "kir_integer_safe<") {
		t.Fatal("missing helper", err)
	}
}
