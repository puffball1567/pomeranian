package kir

import (
	"strings"
	"testing"
)

func sourceErrorTestModule() Module {
	n := ownedVar("n", TypeI64)
	call := Expression{Op: "call", Type: TypeVoid, Target: "raise", Arguments: []Expression{n}}
	guarded := Statement{Op: "try", Name: "error", Type: TypeI64, Body: []Statement{{Op: "discard", Value: &call}, ownedReturn(n)}, Else: []Statement{ownedReturn(ownedVar("error", TypeI64))}}
	entry := Expression{Op: "call", Target: "result", Type: TypeI64, Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "3"}}}
	return Module{Version: Version, Name: "errors", Entry: "entry", Memory: MemoryHosted, Functions: []Function{
		{Name: "Raise", Symbol: "raise", Throws: true, Parameters: []Value{{Name: "n", Type: TypeI64}}, Result: TypeVoid, Body: []Statement{{Op: "throw", Value: &n}}},
		{Name: "Result", Symbol: "result", ExportC: true, Parameters: []Value{{Name: "n", Type: TypeI64}}, Result: TypeI64, Body: []Statement{guarded}},
		{Name: "Entry", Symbol: "entry", ExportC: true, Result: TypeI64, Body: []Statement{ownedReturn(entry)}},
	}}
}
func TestSourceErrorsValidationAndEmission(t *testing.T) {
	m := sourceErrorTestModule()
	data, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Decode(data); err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"throw kir_source_error{p0}", "catch (const kir_source_error&", "static void raise(std::int64_t p0 [[maybe_unused]]) {", "([&]() -> void"} {
		if !strings.Contains(string(cpp), text) {
			t.Fatal("missing exception lowering", text, string(cpp))
		}
	}
	if strings.Contains(string(cpp), "static void raise(std::int64_t p0 [[maybe_unused]]) noexcept") {
		t.Fatal("throwing function cannot be noexcept")
	}
	if _, err = EmitGo(m, "main"); err == nil {
		t.Fatal("source errors leaked into Go output")
	}
	if StatementFallsThrough(m.Functions[0].Body[0]) || StatementFallsThrough(m.Functions[1].Body[0]) {
		t.Fatal("throw/catch return exits lost")
	}
}
func TestSourceErrorsRejections(t *testing.T) {
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Memory = "" },
		func(m *Module) { m.Functions[0].Throws = false },
		func(m *Module) { m.Functions[1].Throws = true },
		func(m *Module) { m.Functions[0].ExportC = true },
		func(m *Module) {
			m.Functions[0].Body[0].Value = &Expression{Op: "constant", Type: TypeBool, Value: "true"}
		},
		func(m *Module) { m.Functions[1].Body[0].Name = "n" },
		func(m *Module) { m.Functions[1].Body[0].Type = TypeBool },
		func(m *Module) { m.Functions[1].Body[0].Then = []Statement{ownedReturn(ownedVar("n", TypeI64))} },
	} {
		m := sourceErrorTestModule()
		mutate(&m)
		if err := Validate(m); err == nil {
			t.Fatal("invalid source error module accepted")
		}
	}
	m := sourceErrorTestModule()
	ref := callableRef("raise", []Type{TypeI64}, TypeVoid)
	if err := validateFunctionValue(ref, functionMap(InferOwnership(m))); err == nil {
		t.Fatal("throwing function became noexcept callback")
	}
}
