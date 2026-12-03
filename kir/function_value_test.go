package kir

import (
	"bytes"
	"strings"
	"testing"
)

func callableRef(symbol string, params []Type, result Type) Expression {
	return Expression{Op: "function-ref", Target: symbol, Type: FunctionType(params, result)}
}
func callableInvoke(callee Expression, args ...Expression) Expression {
	_, result, _ := FunctionInfo(callee.Type)
	return Expression{Op: "indirect-call", Type: result, Arguments: append([]Expression{callee}, args...)}
}
func functionValueModule() Module {
	ref := callableRef("main", []Type{TypeU32}, TypeU32)
	return Module{Version: Version, Name: "callbacks", Entry: "result", Functions: []Function{
		{Name: "Result", Symbol: "result", Result: TypeU32, ExportC: true, Body: []Statement{ownedDeclare("f", ref), ownedReturn(callableInvoke(ownedVar("f", ref.Type), effectConstant(42)))}},
		{Name: "Identity", Symbol: "main", Parameters: []Value{{Name: "x", Type: TypeU32}}, Result: TypeU32, Body: []Statement{ownedReturn(ownedVar("x", TypeU32))}},
	}}
}
func TestFunctionValueTypesAndValidation(t *testing.T) {
	for _, typ := range []Type{
		FunctionType(nil, TypeVoid), FunctionType([]Type{TypeBool, TypeI8, ArrayType(2, TypeU64)}, TypeU32),
		FunctionType([]Type{FunctionType([]Type{TypeI64}, TypeI64)}, RecordType([]RecordField{{"n", TypeI64}})),
	} {
		if _, _, ok := FunctionInfo(typ); !ok {
			t.Fatalf("valid signature: %s", typ)
		}
	}
	for _, typ := range []Type{
		`function:{}`, `function:{"result":"void","parameters":[]}`, `function:{"parameters":[],"result":"void","extra":1}`,
		FunctionType([]Type{TypeVoid}, TypeU32), FunctionType(nil, TypeConstInt), FunctionType([]Type{OwnedScalarType(TypeU32)}, TypeU32),
		FunctionType(nil, OwnedScalarType(TypeU32)),
		FunctionType([]Type{FunctionType(nil, OwnedScalarType(TypeU32))}, TypeU32),
	} {
		if _, _, ok := FunctionInfo(typ); ok {
			t.Fatalf("invalid signature: %s", typ)
		}
	}
	symbolic := FunctionType([]Type{ParameterType("T")}, TypeU32)
	if _, _, ok := FunctionInfo(symbolic); !ok || validFunctionType(symbolic, nil) {
		t.Fatal("symbolic shapes require a declared function context")
	}
	for i, mutate := range []func(*Module){
		func(m *Module) { m.Functions[0].Body[0].Value.Target = "missing" },
		func(m *Module) { m.Functions[0].Body[0].Value.Type = FunctionType(nil, TypeU32) },
		func(m *Module) { m.Functions[0].Body[0].Value.Arguments = []Expression{effectConstant(1)} },
		func(m *Module) { m.Functions[0].Body[0].Value.TypeArguments = []Type{TypeU32} },
		func(m *Module) { m.Functions[1].ExportC = true },
		func(m *Module) { m.Functions[1].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}} },
		func(m *Module) { m.Functions[0].Body[1].Value.Arguments = nil },
		func(m *Module) { m.Functions[0].Body[1].Value.Target = "main" },
		func(m *Module) { m.Functions[0].Body[1].Value.TypeArguments = []Type{TypeU32} },
		func(m *Module) { m.Functions[0].Body[1].Value.Arguments[1] = effectBool(true) },
		func(m *Module) {
			m.Functions[0].Body[1].Value.Arguments[1] = Expression{Op: "constant", Type: TypeConstInt, Value: "4294967296"}
		},
		func(m *Module) {
			f := m.Functions[0].Body[0].Value.Type
			m.Functions[1].Parameters[0].Type = f
			m.Functions[1].ExportC = true
		},
		func(m *Module) { m.Functions[0].Result = m.Functions[0].Body[0].Value.Type },
	} {
		m := functionValueModule()
		mutate(&m)
		if Validate(m) == nil {
			t.Fatalf("invalid mutation %d accepted", i)
		}
	}
	ref := callableRef("main", []Type{TypeU32}, TypeU32)
	if validBinary(Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{ref, ref}}) {
		t.Fatal("function equality accepted")
	}
	if !validArrayElementType(ref.Type) || foreignValueType(ref.Type) {
		t.Fatal("function value storage or foreign ABI boundary is incorrect")
	}
}
func TestFunctionValueExecutionAndIdentity(t *testing.T) {
	m := functionValueModule()
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(before)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []Backend{BackendGo, BackendCPP} {
		code, err := EmitExecutable(m, backend)
		if err != nil {
			t.Fatal(err)
		}
		if got := runExecutableSource(t, backend, code); got != "42\n" {
			t.Fatal(got)
		}
		if backend == BackendCPP && (bytes.Contains(code, []byte("std::function")) || bytes.Contains(code, []byte("new "))) {
			t.Fatal("capture-free callable introduced allocation")
		}
		after, _, err := Encode(m)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("function-reference remapping mutated KIR")
		}
	}
}
func TestFunctionValueEffectAndTypeTraversal(t *testing.T) {
	ref := callableRef("main", []Type{TypeU32}, TypeU32)
	call := callableInvoke(ref, effectConstant(1))
	functions := map[string]Function{"indirect": {Body: []Statement{ownedReturn(call)}}, "caller": {Body: []Statement{ownedReturn(ownedCall("indirect", TypeU32))}}}
	effects := foreignStatefulFunctions(functions)
	if !effects["indirect"] || !effects["caller"] || !expressionHasForeignEffects(call, nil) {
		t.Fatal("unknown callee effects disappeared")
	}
	r := RecordType([]RecordField{{"rows", ArrayType(2, TypeI64)}})
	m := Module{Functions: []Function{{Result: FunctionType([]Type{r}, FunctionType([]Type{ArrayType(2, TypeI64)}, TypeVoid))}}}
	records := moduleRecordTypes(m)
	if !moduleUsesArrays(m) || len(records) != 1 || records[0] != r {
		t.Fatal("nested callable type dependencies disappeared")
	}
	if !strings.Contains(cppType(m.Functions[0].Result), "std::array<std::int64_t, 2>") ||
		!strings.Contains(emitCPPRecords(records), "struct "+strings.TrimPrefix(cppRecordBaseName(r), "kir_records::")+" {") {
		t.Fatal("nested callback record specialization or declaration disappeared")
	}
}
func TestFunctionValueOwnedBodyNativeSafety(t *testing.T) {
	m := functionValueModule()
	m.Memory = MemoryHosted
	x := ownedVar("x", TypeU32)
	m.Functions[1].Body = []Statement{ownedDeclare("owner", ownedNew(x)), ownedReturn(ownedRead(ownedVar("owner", OwnedScalarType(TypeU32))))}
	// Avoid the deliberately reserved main symbol used by the executable test.
	m.Functions[1].Symbol = "callback"
	m.Functions[0].Body[0].Value.Target = "callback"
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main(){for(unsigned i=0;i<1024;++i){if(result()!=42)return 91;}std::puts(\"42\");}\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte("42\n"))
	goCode, err := EmitExecutable(m, BackendGo)
	if err != nil {
		t.Fatal(err)
	}
	if got := runExecutableSource(t, BackendGo, goCode); got != "42\n" {
		t.Fatal(got)
	}
}
