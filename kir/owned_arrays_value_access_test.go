package kir

import "testing"

func ownedArrayValueAccessModule(op string, start bool, index Type) Module {
	m := ownedArrayModule()
	f := &m.Functions[3]
	f.Parameters = f.Parameters[:1]
	args := []Expression{ownedVar("xs", f.Parameters[0].Type)}
	f.Result = TypeI64
	if op == "dynamic-box-at" {
		f.Result = dynamicArrayResult(TypeI64)
		f.Parameters = append(f.Parameters, Value{Name: "index", Type: index})
		args = append(args, ownedVar("index", index))
	} else {
		f.Parameters = append(f.Parameters, Value{Name: "needle", Type: TypeI64})
		args = append(args, ownedVar("needle", TypeI64))
		if start {
			f.Parameters = append(f.Parameters, Value{Name: "start", Type: TypeI64})
			args = append(args, ownedVar("start", TypeI64))
		}
		if op == "dynamic-box-includes" {
			f.Result = TypeBool
		}
	}
	e := Expression{Op: op, Type: f.Result, Arguments: args}
	f.Body = []Statement{ownedReturn(e)}
	return m
}

func TestOwnedArrayValueAccessContracts(t *testing.T) {
	for _, op := range []string{"dynamic-box-index-of", "dynamic-box-last-index-of", "dynamic-box-includes", "dynamic-box-at"} {
		for _, start := range []bool{false, true} {
			m := ownedArrayValueAccessModule(op, start, TypeU64)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(op, err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = EmitCPP(decoded); err != nil {
				t.Fatal(op, err)
			}
			f := InferOwnership(m).Functions[3]
			if f.Parameters[0].Ownership != OwnershipBorrow {
				t.Fatal("read-only access lost borrow", op)
			}
			for _, edit := range []func(*Expression){
				func(e *Expression) { e.Arguments = nil }, func(e *Expression) { e.Type = TypeString },
				func(e *Expression) { e.Target = "metadata" }, func(e *Expression) { e.TypeArguments = []Type{TypeI64} },
				func(e *Expression) { e.Arguments[0].Type = DynamicArrayType(TypeI64) },
				func(e *Expression) { e.Arguments[1].Type = TypeString },
				func(e *Expression) {
					e.Arguments = append(e.Arguments, Expression{Op: "constant", Type: TypeU64, Value: "0"})
				},
			} {
				e := *f.Body[0].Value
				e.Arguments = append([]Expression(nil), e.Arguments...)
				edit(&e)
				if err := validateOwnedArrayAccess(e); err == nil {
					t.Fatal("malformed value access accepted", op, e)
				}
			}
		}
	}
}

func TestOwnedArrayValueAccessStaging(t *testing.T) {
	for _, op := range []string{"dynamic-box-index-of", "dynamic-box-last-index-of", "dynamic-box-includes", "dynamic-box-at", "dynamic-box-read"} {
		e := callbackStageMap()
		e.Op = op
		e.Type = TypeI64
		e.Arguments = []Expression{e.Arguments[0], e.Arguments[2]}
		if op == "dynamic-box-includes" {
			e.Type = TypeBool
		}
		if op == "dynamic-box-at" || op == "dynamic-box-read" {
			e.Type = dynamicArrayResult(TypeI64)
		}
		flow := callbackStageFlow()
		fs := callbackStageFunctions()
		if err := validateOwnershipValue(e, &flow, fs); err != nil {
			t.Fatal(op, "independent input and scalar preparation kept transient borrows", err)
		}
		held := e
		held.Arguments = append([]Expression(nil), e.Arguments...)
		held.Arguments[0] = ownedVar("xs", DynamicArrayType(OwnedScalarType(TypeI64)))
		held.Arguments[1] = ownedCall("edit", TypeI64, held.Arguments[0])
		flow = callbackStageFlow()
		if err := validateOwnershipValue(held, &flow, fs); err == nil {
			t.Fatal(op, "held input was mutated during scalar preparation")
		}
		makeValue := fs["make"]
		makeValue.Parameters = append([]Value(nil), makeValue.Parameters...)
		makeValue.Parameters[0].Ownership = OwnershipConsume
		fs["make"] = makeValue
		flow = callbackStageFlow()
		if err := validateOwnershipValue(e, &flow, fs); err == nil {
			t.Fatal(op, "consumed factory argument reused")
		}
	}
}
