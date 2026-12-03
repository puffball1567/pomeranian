package kir

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestNestedMapCopyAndTransport(t *testing.T) {
	p := ParameterType("T")
	leaf := MapType(TypeString, p)
	packet := RecordType([]RecordField{{"rows", DynamicArrayType(leaf)}, {"table", MapType(TypeString, DynamicArrayType(p))}, {"value", p}})
	for _, bound := range []string{"any", "comparable", "ordered", "integer", "signedInteger", "unsignedInteger", "number", "floating"} {
		f := Function{Name: "Copy", Symbol: "copy_nested_map", TypeParameters: []TypeParameter{{Name: "T", Constraint: bound}}, Parameters: []Value{{Name: "value", Type: packet}}, Result: packet, Body: []Statement{ownedReturn(ownedVar("value", packet))}}
		m := genericFunctionValueModule()
		m.Memory = MemoryHosted
		m.Functions = append(m.Functions, f)
		data, _, err := Encode(m)
		if (err == nil) != (bound != "any") {
			t.Fatal(bound, err)
		}
		if err != nil {
			continue
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(decoded)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("nested Map transport", err)
		}
		if _, err := EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		if !genericCopyValueType(f, packet) || functionComparableValueType(f, packet) || satisfiesTypeParameterConstraint(f, packet, "comparable") {
			t.Fatal("Map copy proof conflated with equality", bound)
		}
		if !reflect.DeepEqual(recordTypeParameters(packet), []string{"T"}) {
			t.Fatal("Map type parameter hidden")
		}
		for _, shape := range []Type{leaf, MapType(TypeString, leaf), DynamicArrayType(leaf), FunctionType([]Type{p}, leaf), packet} {
			if !genericCopyValueType(f, shape) {
				t.Fatal("copy shape", shape)
			}
			if _, ok := DynamicArrayInfo(DynamicArrayType(shape)); !ok {
				t.Fatal("Map-containing Array rejected", shape)
			}
		}
	}
	for _, leaf := range []Type{OwnedScalarType(TypeI64), ScalarRefType(TypeI64), ChannelType(TypeI64), TaskType(TypeI64), SharedBoxType(TypeI64), FunctionType([]Type{ChannelType(TypeI64)}, TypeI64)} {
		invalid := MapType(TypeString, leaf)
		for _, shape := range []Type{MapType(TypeString, invalid), ArrayType(0, invalid), DynamicArrayType(invalid), RecordType([]RecordField{{"table", invalid}}), FunctionType(nil, invalid)} {
			if dynamicArrayValueElement(shape, 0) || genericCopyValueType(Function{}, shape) {
				t.Fatal("capability hidden in nested Map", shape)
			}
		}
	}
}
func TestNestedMapStorageDepth(t *testing.T) {
	wrappers := []struct {
		wrap   func(Type) Type
		levels int
	}{
		{func(t Type) Type { return MapType(TypeString, t) }, 36},
		{func(t Type) Type { return ArrayType(0, MapType(TypeString, t)) }, 18},
		{func(t Type) Type { return RecordType([]RecordField{{"child", ArrayType(0, MapType(TypeString, t))}}) }, 12},
		{func(t Type) Type { return FunctionType(nil, ArrayType(0, MapType(TypeString, t))) }, 12},
	}
	for _, wrapper := range wrappers {
		typ := TypeI64
		for i := 0; i < 5; i++ {
			typ = wrapper.wrap(typ)
		}
		if !dynamicArrayValueElement(typ, 0) {
			t.Fatal("ordinary nested shape rejected", typ)
		}
		for i := 5; i < wrapper.levels; i++ {
			typ = wrapper.wrap(typ)
		}
		if dynamicArrayValueElement(typ, 0) {
			t.Fatal("mixed containers reset the depth budget")
		}
	}
	for _, typ := range []Type{"array:00:map:string:i64", "array:2147483648:map:string:i64", "map:parameter:_:i64", `record:[{"name":"_","type":"map:string:i64"}]`, `record:[{"name":"x","type":"map:string:i64"},{"name":"x","type":"i64"}]`, `function:{"parameters":["void"],"result":"map:string:i64"}`, "map:string:"} {
		if dynamicArrayValueElement(typ, 0) {
			t.Fatal("malformed storage node accepted", typ)
		}
	}
}
func TestNestedMapDependencies(t *testing.T) {
	payload := RecordType([]RecordField{{"values", DynamicArrayType(TypeString)}})
	table := MapType(TypeI64, payload)
	fn := FunctionType(nil, MapType(TypeBool, DynamicArrayType(TypeF64)))
	typ := DynamicArrayType(RecordType([]RecordField{{"rows", DynamicArrayType(table)}, {"run", fn}}))
	m := genericFunctionValueModule()
	m.Memory = MemoryHosted
	m.Functions = append(m.Functions, Function{Name: "Unused", Symbol: "unused_nested_maps", Parameters: []Value{{Name: "data", Type: typ}}, Result: TypeVoid})
	if !moduleUsesMaps(m) || !moduleUsesDynamicArrays(m) || !moduleUsesFloating(m) || !moduleUsesStrings(m) {
		t.Fatal("Array/signature hid nested Map dependencies")
	}
	if err := Validate(m); err != nil {
		t.Fatal(err)
	}
	code, err := EmitCPP(m)
	if err != nil || !strings.Contains(string(code), "std::unordered_map<") || !strings.Contains(string(code), cppRecordBaseName(payload)) {
		t.Fatal("nested dependency emission", err)
	}
	m.Memory = ""
	if Validate(m) == nil {
		t.Fatal("unused nested Map bypassed hosted allocation policy")
	}
}
