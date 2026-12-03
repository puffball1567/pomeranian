package kir

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func borrowedSortModule(op string, dynamic, indexed bool) Module {
	m := borrowedArrayModule()
	f := &m.Functions[len(m.Functions)-1]
	result := TypeU32
	if op == "borrowed-array-toSorted" {
		f.Parameters = append(f.Parameters, Value{Name: "rhs", Type: TypeU32})
		result = TypeI64
	} else if indexed {
		f.Parameters = append(f.Parameters, Value{Name: "index", Type: TypeI64})
	}
	f.Result = result
	f.Body = []Statement{ownedDiscard(ownedCall("write", TypeVoid, ownedVar("r", f.Parameters[0].Type))), ownedReturn(Expression{Op: "constant", Type: result, Value: "0"})}
	e := *m.Functions[2].Body[1].Value
	e.Op = op
	if dynamic {
		e.Type = DynamicArrayType(TypeU32)
		e.Arguments = append([]Expression(nil), e.Arguments...)
		e.Arguments[0].Op = "dynamic-new"
		e.Arguments[0].Type = e.Type
	}
	m.Functions[2].Body = append(m.Functions[2].Body[:1], ownedDiscard(e), ownedReturn(effectConstant(0)))
	return m
}
func TestBorrowedSortTransport(t *testing.T) {
	for _, op := range []string{"borrowed-array-toSorted", "borrowed-array-toSortedBy"} {
		for _, dynamic := range []bool{false, true} {
			for _, indexed := range []bool{false, true} {
				if indexed && op == "borrowed-array-toSorted" {
					continue
				}
				t.Run(fmt.Sprintf("%s/%t/%t", op, dynamic, indexed), func(t *testing.T) {
					m := borrowedSortModule(op, dynamic, indexed)
					data, _, err := Encode(m)
					if err != nil {
						t.Fatal(err)
					}
					n, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, _, err := Encode(n)
					if err != nil || !bytes.Equal(data, again) {
						t.Fatal("sort canonical transport", err)
					}
					cpp, err := EmitCPP(n)
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(string(cpp), "std::ref(") {
						t.Fatal("receiver copied")
					}
					if _, err := EmitExecutable(n, BackendCPP); err != nil {
						t.Fatal(err)
					}
					library := n
					library.Library = true
					library.Entry = ""
					library.Functions = append([]Function(nil), n.Functions...)
					library.Functions[2].ExportC = false
					library.Exports = []Export{{Name: "answer", Symbol: library.Functions[2].Symbol}}
					artifact, err := EmitLibrary(library, BackendCPP, "borrowed_sort")
					if err != nil {
						t.Fatal("private sort target library linkage", err)
					}
					if strings.Contains(string(artifact.Header), "kir_owned") {
						t.Fatal("private receiver type escaped public header")
					}

				})
			}
		}
	}
}
func TestBorrowedSortResultGuards(t *testing.T) {
	for _, op := range []string{"borrowed-array-toSorted", "borrowed-array-toSortedBy"} {
		for _, dynamic := range []bool{false, true} {
			m := InferOwnership(borrowedSortModule(op, dynamic, false))
			e := *m.Functions[2].Body[1].Value
			fs := functionMap(m)
			bad := TypeF64
			if op == "borrowed-array-toSorted" {
				bad = TypeU64
			}
			f := fs[e.Target]
			f.Result = bad
			fs[e.Target] = f
			if err := validateBorrowedArrayAlgorithm(Function{}, e, fs); err == nil {
				t.Fatal("unsupported comparator/key result", op, dynamic)
			}
		}
	}
}
func TestBorrowedSortReceiverGuards(t *testing.T) {
	for _, op := range []string{"borrowed-array-toSorted", "borrowed-array-toSortedBy"} {
		m := borrowedSortModule(op, false, false)
		m.Functions[2].Body[0].ReadOnly = true
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "read-only") {
			t.Fatal("mutable sorting receiver became readonly", err)
		}
		m = borrowedSortModule(op, false, false)
		f := &m.Functions[len(m.Functions)-1]
		p := f.Parameters[0]
		p.Name = "alias"
		f.Parameters = append(append([]Value{}, f.Parameters[:1]...), append([]Value{p}, f.Parameters[1:]...)...)
		e := m.Functions[2].Body[1].Value
		e.Arguments = append(e.Arguments, e.Arguments[1])
		if err := Validate(m); err == nil || !strings.Contains(err.Error(), "incompatible") {
			t.Fatal("sorting mutable receiver alias accepted", err)
		}
	}
}
