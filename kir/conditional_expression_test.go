package kir

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestSelectScalarRoundtrip(t *testing.T) {
	for _, typ := range []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		t.Run(string(typ), func(t *testing.T) {
			a, b := Expression{Op: "constant", Type: typ, Value: "7"}, Expression{Op: "constant", Type: typ, Value: "9"}
			if typ == TypeBool {
				a.Value = "true"
				b.Value = "false"
			}
			value := selectValue(effectBool(false), a, b)
			m := Module{Version: Version, Name: "select_scalar", Entry: "result", Functions: []Function{{Name: "Result", Symbol: "result", ExportC: true, Result: typ, Body: []Statement{ownedReturn(value)}}}}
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
			code, err := EmitGo(m, "selectscalar")
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "select.go", code, 0)
			if err != nil {
				t.Fatal(err)
			}
			config := types.Config{}
			if _, err = config.Check("selectscalar", fset, []*ast.File{file}, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func selectValue(condition, a, b Expression) Expression {
	return Expression{Op: "select", Type: a.Type, Arguments: []Expression{condition, a, b}}
}

func TestSelectValidation(t *testing.T) {
	good := func() Expression { return selectValue(effectBool(true), effectConstant(1), effectConstant(2)) }
	if err := validateSelect(good()); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Expression){
		func(e *Expression) { e.Arguments = e.Arguments[:2] },
		func(e *Expression) { e.Type = TypeVoid },
		func(e *Expression) { e.Arguments[0] = effectConstant(0) },
		func(e *Expression) { e.Arguments[1] = effectBool(false) },
		func(e *Expression) { e.Arguments[2] = effectBool(false) },
		func(e *Expression) { e.Operator = "?" },
		func(e *Expression) { e.Target = "other" },
		func(e *Expression) {
			e.Arguments[1] = ownedRead(Expression{Op: "record-field", Name: "owner", Type: OwnedScalarType(TypeU32)})
		},
	} {
		e := good()
		change(&e)
		if err := validateSelect(e); err == nil {
			t.Fatalf("invalid select accepted: %+v", e)
		}
	}
}

func TestSelectRecordValueExecution(t *testing.T) {
	typ := RecordType([]RecordField{{"value", TypeI64}})
	constant := func(value string) Expression { return Expression{Op: "constant", Type: TypeI64, Value: value} }
	record := func(value Expression) Expression {
		return Expression{Op: "record-new", Type: typ, Fields: []string{"value"}, Arguments: []Expression{value}}
	}
	good := record(constant("42"))
	trap := record(effectBinary("/", TypeI64, constant("1"), ownedVar("zero", TypeI64)))
	for _, condition := range []bool{false, true} {
		left, right := good, trap
		if !condition {
			left, right = trap, good
		}
		selected := selectValue(effectBool(condition), left, right)
		field := Expression{Op: "record-field", Type: TypeI64, Name: "value", Arguments: []Expression{selected}}
		m := Module{Version: Version, Name: "selected_record", Entry: "result", Functions: []Function{{Name: "Result", Symbol: "result", ExportC: true, Result: TypeI64, Body: []Statement{ownedDeclare("zero", constant("0")), ownedReturn(field)}}}}
		encoded, _, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatal(err)
		}
		for _, backend := range []Backend{BackendGo, BackendCPP} {
			code, err := EmitExecutable(decoded, backend)
			if err != nil {
				t.Fatal(err)
			}
			if got := runExecutableSource(t, backend, code); got != "42\n" {
				t.Fatal(got)
			}
		}
	}
}

func TestSelectForeignDifferential(t *testing.T) {
	m := functionValueForeignModule()
	m.Name = "select_effects"
	u := TypeU32
	seed := ownedVar("seed", u)
	p := func(tag uint32, value Expression) Expression {
		return ownedCall("switch_probe", u, effectConstant(tag), value)
	}
	cond := effectBinary("==", TypeBool, effectBinary("&", u, p(1, seed), effectConstant(1)), effectConstant(0))
	choice := selectValue(cond, p(2, seed), p(3, effectConstant(7)))
	values := []Expression{
		choice,
		ownedCall("callback", u, choice, p(5, seed)),
		effectBinary("+", u, choice, p(6, seed)),
		selectValue(cond, selectValue(effectBool(false), p(7, seed), p(8, seed)), p(9, seed)),
	}
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, value := range values {
			condition := effectBinary("==", TypeBool, ownedVar("mode", u), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &condition, Then: []Statement{voidDiscard(ownedCall("v_record", TypeVoid, value, seed))}})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", u)))
	}
	checkArrayForeignDifferential(t, m, "testdata/select_effects_oracle.go", len(values), 9931)
}
