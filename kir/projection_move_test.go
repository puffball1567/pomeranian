package kir

import (
	"reflect"
	"strings"
	"testing"
)

func projectionMoveFixture() (Statement, []Statement) {
	child := RecordType([]RecordField{{Name: "text", Type: TypeString}})
	root := Statement{Op: "declare", Name: "ordinary", Type: RecordType([]RecordField{
		{Name: "text", Type: TypeString}, {Name: "words", Type: ArrayType(2, TypeString)},
		{Name: "child", Type: child}, {Name: "size", Type: TypeI64},
	})}
	base := Expression{Op: "variable", Name: root.Name, Type: root.Type}
	var projections []Statement
	for _, name := range []string{"text", "words", "child", "size"} {
		_, typ, _ := RecordFieldInfo(root.Type, name)
		value := Expression{Op: "record-field", Name: name, Type: typ, Arguments: []Expression{base}}
		projections = append(projections, Statement{Op: "declare", Name: "local_" + name, Type: typ, Value: &value})
	}
	return root, projections
}

func TestCPPProjectionMoves(t *testing.T) {
	root, projections := projectionMoveFixture()
	body := append([]Statement{root}, projections...)
	want := map[int]bool{1: true, 2: true, 3: true}
	if got := cppProjectionMoves(body); !reflect.DeepEqual(got, want) {
		t.Fatal("disjoint owning fields", got)
	}
	duplicate := projections[0]
	duplicate.Name = "duplicate"
	body = append([]Statement{root, duplicate}, projections...)
	if got := cppProjectionMoves(body); !reflect.DeepEqual(got, map[int]bool{3: true, 4: true}) {
		t.Fatal("repeated field must retain both copies; disjoint fields can move", got)
	}
	bindings, types := map[string]string{}, map[string]Type{}
	index := 0
	code, err := emitCPPStatements(Function{}, append([]Statement{root}, projections...), bindings, types, nil, &index, 1, nil, cppContractProof{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(code, "std::move((l0).") != 3 || strings.Contains(code, "std::move(l0)") {
		t.Fatal("must move only the selected fields", code)
	}
	if root.Value != nil || projections[0].Value.Arguments[0].Name != root.Name || bindings[root.Name] != "l0" {
		t.Fatal("analysis/emission mutated source values or substituted root bindings")
	}
}

func TestCPPProjectionMoveLaterMentions(t *testing.T) {
	root, projections := projectionMoveFixture()
	read := Expression{Op: "variable", Name: root.Name, Type: root.Type}
	discard := Statement{Op: "discard", Value: &read}
	call := Expression{Op: "call", Type: root.Type, Arguments: []Expression{read}}
	indexRead := Expression{Op: "record-field", Name: "size", Type: TypeI64, Arguments: []Expression{read}}
	for name, later := range map[string]Statement{
		"whole read":   discard,
		"field read":   {Op: "discard", Value: projections[0].Value},
		"call":         {Op: "discard", Value: &call},
		"assign":       {Op: "assign", Name: root.Name},
		"field write":  {Op: "record-set", Name: root.Name},
		"mixed write":  {Op: "value-set", Name: root.Name},
		"block":        {Op: "block", Body: []Statement{discard}},
		"then":         {Op: "if", Then: []Statement{discard}},
		"else":         {Op: "if", Else: []Statement{discard}},
		"loop":         {Op: "while", Body: []Statement{discard}},
		"condition":    {Op: "if", Condition: &read},
		"case value":   {Op: "switch", Cases: []SwitchCase{{Values: []Expression{read}}}},
		"case body":    {Op: "switch", Cases: []SwitchCase{{Body: []Statement{discard}}}},
		"index":        {Op: "array-set", Indices: []Expression{indexRead}},
		"single index": {Op: "array-set", Index: &indexRead},
		"path index":   {Op: "value-set", Path: []ValueStep{{Index: &indexRead}}},
		"nested write": {Op: "if", Then: []Statement{{Op: "assign", Name: root.Name}}},
		"capture":      {Op: "discard", Value: &Expression{Op: "function-value", Arguments: []Expression{read}}},
	} {
		t.Run(name, func(t *testing.T) {
			body := append(append([]Statement{root}, projections...), later)
			if got := cppProjectionMoves(body); len(got) != 0 {
				t.Fatal("later mention was missed", got)
			}
		})
	}
}

func TestCPPProjectionMoveBoundaries(t *testing.T) {
	root, projections := projectionMoveFixture()
	if got := cppProjectionMoves(projections); len(got) != 0 {
		t.Fatal("nonlocal/parameter storage was moved", got)
	}
	interruption := Statement{Op: "discard", Value: &Expression{Op: "constant", Type: TypeI64, Value: "0"}}
	body := append([]Statement{root, interruption}, projections...)
	if got := cppProjectionMoves(body); len(got) != 0 {
		t.Fatal("nonadjacent projections were moved", got)
	}
	for name, change := range map[string]func(*Statement){
		"assignment":    func(s *Statement) { s.Op = "assign" },
		"root rebind":   func(s *Statement) { s.Name = root.Name },
		"wrong type":    func(s *Statement) { s.Type = TypeI64 },
		"missing value": func(s *Statement) { s.Value = nil },
		"wrong base": func(s *Statement) {
			e := *s.Value
			e.Arguments = []Expression{{Op: "variable", Name: "other", Type: root.Type}}
			s.Value = &e
		},
		"computed base": func(s *Statement) {
			e := *s.Value
			e.Arguments = []Expression{{Op: "call", Name: root.Name, Type: root.Type}}
			s.Value = &e
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := projections[0]
			change(&s)
			if got := cppProjectionMoves([]Statement{root, s}); len(got) != 0 {
				t.Fatal("unsupported projection was moved", got)
			}
		})
	}
	for _, typ := range []Type{TypeString, ArrayType(1, TypeString), RecordType([]RecordField{{Name: "n", Type: TypeI64}})} {
		candidate := root
		candidate.Type = typ
		if got := cppProjectionMoves(append([]Statement{candidate}, projections...)); len(got) != 0 {
			t.Fatal("unsupported/nonowning record root was moved", got)
		}
	}
}
