package kir

import (
	"bytes"
	"fmt"
	"testing"
)

func callbackStorageType(fn Type) Type {
	return RecordType([]RecordField{{"rows", ArrayType(2, RecordType([]RecordField{{"callback", fn}}))}})
}
func callbackStorageValue(first, second Expression) Expression {
	row := func(f Expression) Expression {
		return Expression{Op: "record-new", Type: RecordType([]RecordField{{"callback", f.Type}}), Fields: []string{"callback"}, Arguments: []Expression{f}}
	}
	a, b := row(first), row(second)
	array := Expression{Op: "array-new", Type: ArrayType(2, a.Type), Arguments: []Expression{a, b}}
	return Expression{Op: "record-new", Type: callbackStorageType(first.Type), Fields: []string{"rows"}, Arguments: []Expression{array}}
}
func callbackStoragePath(index Expression) []ValueStep {
	return []ValueStep{{Field: "rows"}, pathIndex(index), {Field: "callback"}}
}
func callbackStorageModule() Module {
	m := functionValueModule()
	ref := callableRef("main", []Type{TypeU32}, TypeU32)
	data := callbackStorageValue(ref, ref)
	path := callbackStoragePath(effectConstant(0))
	m.Functions[0].Body = []Statement{ownedDeclare("data", data), ownedReturn(callableInvoke(pathRead(ownedVar("data", data.Type), path), effectConstant(42)))}
	return m
}
func TestCallbackStorageExecutionAndIdentity(t *testing.T) {
	m := callbackStorageModule()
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
		if backend == BackendCPP {
			stored := m.Functions[0].Body[0].Type
			_, rows, _ := RecordFieldInfo(stored, "rows")
			_, row, _ := ArrayInfo(rows)
			_, callback, _ := RecordFieldInfo(row, "callback")
			comparable := RecordType([]RecordField{{"callback", TypeU32}})
			emptyRows := RecordType([]RecordField{{"rows", ArrayType(0, callback)}})
			vector := RecordType([]RecordField{{"callback", DynamicArrayType(TypeU32)}})
			mapping := RecordType([]RecordField{{"callback", MapType(TypeU32, TypeU32)}})
			code = fmt.Appendf(code, `
#include <unordered_map>
#include <vector>
template<class T> concept HasEquality = requires(const T& a, const T& b) { a == b; };
static_assert(!HasEquality<%s>);
static_assert(!HasEquality<%s>);
static_assert(!HasEquality<%s>);
static_assert(!HasEquality<%s>);
static_assert(!HasEquality<%s>);
static_assert(HasEquality<%s>);
`, cppType(stored), cppType(row), cppType(emptyRows), cppType(vector), cppType(mapping), cppType(comparable))
		}
		if got := runExecutableSource(t, backend, code); got != "42\n" {
			t.Fatal(got)
		}
		after, _, err := Encode(m)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("stored reference remapping mutated KIR")
		}
	}
}
func TestCallbackStorageValidation(t *testing.T) {
	fn := FunctionType([]Type{TypeU32}, TypeU32)
	for _, typ := range []Type{fn, ArrayType(0, fn), ArrayType(2, fn), callbackStorageType(fn), RecordType([]RecordField{{"x", ArrayType(2, callbackStorageType(fn))}})} {
		if !validFunctionType(typ, nil) || !containsFunctionStorage(typ) || comparableValueType(typ) || foreignValueType(typ) {
			t.Fatalf("storage contract: %s", typ)
		}
		f := Function{Name: "Probe", Result: TypeVoid}
		if _, err := validateStatements(f, []Statement{{Op: "declare", Name: "x", Type: typ}}, map[string]Type{}, nil, nil, false, false, false); err != nil {
			t.Fatal(err)
		}
		for _, op := range []string{"==", "!=", "<", "<="} {
			if validBinary(effectBinary(op, TypeBool, ownedVar("x", typ), ownedVar("y", typ))) {
				t.Fatal("function storage compared")
			}
		}
	}
	for _, typ := range []Type{TypeBool, ArrayType(0, TypeU32), RecordType([]RecordField{{"x", ArrayType(2, TypeI64)}})} {
		if containsFunctionStorage(typ) || !comparableValueType(typ) {
			t.Fatal("ordinary value semantics regressed")
		}
	}
	for _, mutate := range []func(*Module){
		func(m *Module) { m.Functions[0].Body[0].Value.Arguments = nil },
		func(m *Module) {
			m.Functions[0].Body[0].Value.Arguments[0].Arguments[0].Arguments[0] = effectConstant(0)
		},
		func(m *Module) { m.Functions[0].Result = m.Functions[0].Body[0].Type },
	} {
		m := callbackStorageModule()
		mutate(&m)
		if Validate(m) == nil {
			t.Fatal("invalid callable storage accepted")
		}
	}
}
func TestCallbackStorageOwnedBodyNativeSafety(t *testing.T) {
	m := callbackStorageModule()
	m.Memory = MemoryHosted
	// Stored callbacks own no environment. Each invocation can nevertheless
	// create body-local hosted resources whose cleanup remains automatic.
	m.Functions[1].Symbol = "callback"
	x := ownedVar("x", TypeU32)
	m.Functions[1].Body = []Statement{ownedDeclare("owner", ownedNew(x)), ownedReturn(ownedRead(ownedVar("owner", OwnedScalarType(TypeU32))))}
	ref := callableRef("callback", []Type{TypeU32}, TypeU32)
	*m.Functions[0].Body[0].Value = callbackStorageValue(ref, ref)
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main(){for(unsigned i=0;i<1024;++i){if(result()!=42)return 91;}std::puts(\"42\");}\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte("42\n"))
	code, err := EmitExecutable(m, BackendGo)
	if err != nil {
		t.Fatal(err)
	}
	if got := runExecutableSource(t, BackendGo, code); got != "42\n" {
		t.Fatal(got)
	}
}
