package kir

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestNativeUnionAlignmentDescriptor(t *testing.T) {
	const fields = `[{"name":"code","type":"i16"},{"name":"timestamp","type":"u64"}]`
	unaligned := Type("native-union:" + fields)
	if members, spec, ok := nativeUnionDescriptor(unaligned); !ok || len(members) != 2 || len(spec) != 0 {
		t.Fatal("legacy union descriptor lost its default alignment")
	}
	boundary := Type(`native-struct:Boundary:align=32,0:[{"name":"value","type":"u8"}]`)
	union := Type("native-union:align=4+@" + hex.EncodeToString([]byte(boundary)) + ",16,0:" + fields)
	wrapper := Type("native-struct:Wrapper:align=@" + hex.EncodeToString([]byte(union)) + ",0:" +
		`[{"name":"value","type":"u16"}]`)
	if fields, ok := NativeUnionFields(union); !ok || fields[0].Name != "code" || nativeUnionMember(union, "timestamp") != TypeU64 {
		t.Fatal("aligned union lost its member descriptors")
	}
	if typeUses(wrapper, isNativeUnion) {
		t.Fatal("alignment dependency was treated as union storage")
	}
	e := Expression{Op: "layout-align", Type: TypeI64, TypeArguments: []Type{wrapper}}
	m := Module{Version: Version, Name: "alignment", Entry: "result", Functions: []Function{{
		Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{ownedReturn(e)},
	}}}
	generated, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	code := string(generated)
	structIndex := strings.Index(code, "struct alignas(32ULL) "+cppNativeStructName(boundary))
	unionIndex := strings.Index(code, "union alignas(kir_strictest_native_alignment<4ULL, alignof("+cppNativeStructName(boundary)+")>())")
	wrapperIndex := strings.Index(code, "struct alignas(alignof("+cppNativeUnionName(union)+")) "+cppNativeStructName(wrapper))
	if structIndex < 0 || unionIndex <= structIndex || wrapperIndex <= unionIndex || !strings.Contains(code, "alignas(16ULL) std::int16_t code;") {
		t.Fatalf("alignment dependencies or declarations are incorrect:\n%s", code)
	}
	for _, invalid := range []string{"", "32,16", "32,3,0", "32,@766f6964,0", "0,0,0", "0+1,16,0"} {
		if _, ok := NativeUnionFields(Type("native-union:align=" + invalid + ":" + fields)); ok {
			t.Errorf("accepted invalid union alignment %q", invalid)
		}
	}
}
