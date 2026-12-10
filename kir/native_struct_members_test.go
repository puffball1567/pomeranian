package kir

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNativeStructMemberDefinitionsFollowDependencies(t *testing.T) {
	child := Type(`native-struct:ZChild:[{"name":"item","type":"f32"}]`)
	fields, err := json.Marshal([]RecordField{{Name: "child", Type: child}, {Name: "copy", Type: child}})
	if err != nil {
		t.Fatal(err)
	}
	parent := Type("native-struct:AParent:" + string(fields))
	offset := Expression{Op: "layout-offset", Name: "child.item", Type: TypeI64, TypeArguments: []Type{parent}}
	m := Module{Version: Version, Name: "nested", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true,
		Body: []Statement{{Op: "return", Value: &offset}},
	}}}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(cpp)
	childDefinition := "struct " + cppNativeStructName(child) + " {"
	parentDefinition := "struct " + cppNativeStructName(parent) + " {"
	dependency, container := strings.Index(text, childDefinition), strings.Index(text, parentDefinition)
	if dependency < 0 || container < 0 || dependency >= container || strings.Count(text, childDefinition) != 1 {
		t.Fatal("expected a single definition of the child before the parent")
	}
	if !strings.Contains(text, "KIR requires IEEE binary32/binary64") {
		t.Fatal("a floating member used only through the parent lost its target guard")
	}
	for _, step := range []struct {
		container Type
		member    string
	}{{parent, "child"}, {child, "item"}} {
		query := "using kir_layout_type = " + cppNativeStructName(step.container) + "; return offsetof(kir_layout_type, " + step.member + ");"
		if !strings.Contains(text, query) {
			t.Fatalf("missing native offset for %s", step.member)
		}
	}
}

func TestNativeStructMemberWritesRequireMutableRoot(t *testing.T) {
	child := Type(`native-struct:Child:[{"name":"item","type":"u8"}]`)
	fields, err := json.Marshal([]RecordField{{Name: "child", Type: child}})
	if err != nil {
		t.Fatal(err)
	}
	parent := Type("native-struct:Parent:" + string(fields))
	initial := Expression{Op: "native-struct-new", Type: parent}
	binding := Expression{Op: "variable", Name: "root", Type: parent}
	one := Expression{Op: "constant", Type: TypeU8, Value: "1"}
	for _, tc := range []struct {
		name     string
		receiver Expression
		readOnly bool
		want     string
	}{
		{"mutable binding", binding, false, ""},
		{"const binding", binding, true, "mutable local"},
		{"temporary receiver", initial, false, "named member"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			read := Expression{Op: "native-struct-read", Name: "child", Type: child, Arguments: []Expression{tc.receiver}}
			write := Expression{Op: "native-struct-write", Name: "item", Type: TypeVoid, Arguments: []Expression{read, one}}
			module := Module{Version: Version, Name: "nested", Entry: "result", Functions: []Function{{
				Name: "result", Symbol: "result", Result: TypeU8, ExportC: true,
				Body: []Statement{
					{Op: "declare", Name: "root", Type: parent, Value: &initial, ReadOnly: tc.readOnly},
					{Op: "discard", Value: &write}, {Op: "return", Value: &one},
				},
			}}}
			err := Validate(module)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted %q, got %v", tc.want, err)
			}
		})
	}
}
