package kir

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type cppNativeAggregate struct {
	kind, name string
	fields     []RecordField
	alignments [][]nativeAlignment
}

func cppNativeAggregateDeclaration(t Type) (cppNativeAggregate, bool) {
	if strings.HasPrefix(string(t), "native-struct:") {
		fields, alignments, ok := nativeStructDescriptor(t)
		return cppNativeAggregate{"struct", cppNativeStructName(t), fields, alignments}, ok
	}
	if strings.HasPrefix(string(t), "native-union:") {
		fields, alignments, ok := nativeUnionDescriptor(t)
		return cppNativeAggregate{"union", cppNativeUnionName(t), fields, alignments}, ok
	}
	return cppNativeAggregate{}, false
}

func emitCPPNativeAggregateTypes(m Module) string {
	roots := map[Type]bool{}
	arrayExtents := map[uint64]bool{}
	collect := func(t Type) {
		if element := nativeStructArrayElement(t); element != "" {
			t = element
		}
		if strings.HasPrefix(string(t), "native-struct:") || strings.HasPrefix(string(t), "native-union:") {
			roots[t] = true
		}
	}
	var collectDeclarations func([]Statement)
	collectDeclarations = func(body []Statement) {
		for _, statement := range body {
			collect(statement.Type)
			for _, nested := range statementBodies(statement) {
				collectDeclarations(nested)
			}
		}
	}
	for _, f := range m.Functions {
		collect(f.Result)
		for _, p := range f.Parameters {
			collect(p.Type)
		}
		collectDeclarations(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			collect(e.Type)
			for _, t := range e.TypeArguments {
				collect(t)
			}
			if nativeStructArrayAccess(e.Op) {
				dimensions, _, _ := NativeStructArrayShape(nativeStructMember(e.Arguments[0].Type, e.Name))
				for i, index := range nativeStructArrayIndices(e) {
					if index.Op != "constant" {
						arrayExtents[dimensions[i]] = true
					}
				}
			}
		})
	}
	types := map[Type]bool{}
	var ordered []cppNativeAggregate
	usesArrayAlignment := false
	usesMultipleAlignments := false
	var define func(Type)
	define = func(t Type) {
		if types[t] {
			return
		}
		decl, ok := cppNativeAggregateDeclaration(t)
		if !ok {
			return
		}
		types[t] = true
		// A by-value member requires a complete native definition.
		for _, field := range decl.fields {
			if _, element, ok := NativeStructArrayShape(field.Type); ok {
				define(element)
			} else {
				define(field.Type)
			}
		}
		for _, slot := range decl.alignments {
			usesMultipleAlignments = usesMultipleAlignments || len(slot) > 1
		}
		for _, typ := range nativeAlignmentTypes(decl.alignments) {
			if _, element, ok := NativeStructArrayShape(typ); ok {
				usesArrayAlignment = true
				typ = element
			}
			define(typ)
		}
		ordered = append(ordered, decl)
	}
	for _, t := range slices.Sorted(maps.Keys(roots)) {
		define(t)
	}
	var code strings.Builder
	if usesArrayAlignment {
		code.WriteString("#include <array>\n")
	}
	if usesMultipleAlignments {
		code.WriteString(cppStrongestAlignmentHelper)
	}
	for _, length := range slices.Sorted(maps.Keys(arrayExtents)) {
		code.WriteString(cppNativeArrayIndexHelper(length))
	}
	names := map[string]bool{}
	for _, decl := range ordered {
		names[decl.name] = true
		for _, field := range decl.fields {
			names[field.Name] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		fmt.Fprintf(&code, "#if defined(%s)\n#error \"A macro conflicts with native aggregate name %s\"\n#endif\n", name, name)
	}
	for _, decl := range ordered {
		alignments := decl.alignments
		typeAlignment := cppStrongestAlignment(cppNativeAlignments(alignments, 0))
		code.WriteString(decl.kind + " ")
		if typeAlignment != "" {
			fmt.Fprintf(&code, "alignas(%s) ", typeAlignment)
		}
		fmt.Fprintf(&code, "%s {\n", decl.name)
		for i, field := range decl.fields {
			memberAlignment := cppStrongestAlignment(cppNativeAlignments(alignments, i+1))
			code.WriteString("  ")
			if memberAlignment != "" {
				fmt.Fprintf(&code, "alignas(%s) ", memberAlignment)
			}
			dimensions, element, array := NativeStructArrayShape(field.Type)
			if !array {
				element = field.Type
			}
			fmt.Fprintf(&code, "%s %s", cppType(element), field.Name)
			for _, length := range dimensions {
				fmt.Fprintf(&code, "[%d]", length)
			}
			code.WriteString(";\n")
			if memberAlignment != "" {
				fmt.Fprintf(&code, "  static_assert(alignof(decltype(%s)) <= %s, \"alignas cannot weaken native member alignment\");\n", field.Name, memberAlignment)
			}
		}
		code.WriteString("};\n")
		if typeAlignment != "" {
			fmt.Fprintf(&code, "static_assert(alignof(%s) == %s, \"alignas cannot weaken native %s alignment\");\n", decl.name, typeAlignment, decl.kind)
		}
	}
	return code.String()
}
