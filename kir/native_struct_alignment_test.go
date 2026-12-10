package kir

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestNativeStructAlignmentDescriptor(t *testing.T) {
	const fields = `[{"name":"tag","type":"u8"},{"name":"items","type":"array:2:u16"}]`
	plain := Type("native-struct:Sample:" + fields)
	aligned := Type("native-struct:Sample:align=64,0,16:" + fields)
	if _, alignment, ok := nativeStructDescriptor(plain); !ok || len(alignment) != 0 {
		t.Fatal("legacy native struct descriptor lost its default alignment")
	}
	layout, alignment, ok := nativeStructDescriptor(aligned)
	if !ok || len(layout) != 2 || layout[1].Type != ArrayType(2, TypeU16) ||
		len(alignment) != 3 || len(alignment[0]) != 1 || alignment[0][0].bytes != 64 ||
		len(alignment[1]) != 0 || len(alignment[2]) != 1 || alignment[2][0].bytes != 16 ||
		cppNativeStructName(plain) == cppNativeStructName(aligned) {
		t.Fatalf("native struct alignment lost from the descriptor: %v %v", layout, alignment)
	}
	for _, invalid := range []string{"", "0,0,0", "64,16", "64,0,16,0", "064,0,16", "64,0,3", "64,0,-8", "64,0,18446744073709551616"} {
		if _, ok := NativeStructFields(Type("native-struct:Invalid:align=" + invalid + ":" + fields)); ok {
			t.Errorf("accepted invalid alignment descriptor %q", invalid)
		}
	}
	m := Module{Functions: []Function{{Result: aligned}}}
	code := emitCPPNativeAggregateTypes(m)
	for _, want := range []string{"struct alignas(64ULL)", "alignas(16ULL) std::uint16_t items[2];",
		"alignof(decltype(items)) <= 16ULL", "alignof(" + cppNativeStructName(aligned) + ") == 64ULL"} {
		if !strings.Contains(code, want) {
			t.Fatalf("native alignment constraint %q missing from C++:\n%s", want, code)
		}
	}
}

func TestNativeStructMultipleAlignmentsDescriptor(t *testing.T) {
	const fields = `[{"name":"value","type":"u32"}]`
	const scalar = "@753634" // uint64
	for _, invalid := range []string{"8+,4", "+8,4", "8++4,0", "8+0,4", "0+8,4", "1+3,0", "16," + scalar + "+@", "16;32,4"} {
		if _, ok := NativeStructFields(Type("native-struct:Invalid:align=" + invalid + ":" + fields)); ok {
			t.Errorf("accepted invalid combined alignment descriptor %q", invalid)
		}
	}
	aligned := Type("native-struct:Sample:align=4+32,1+" + scalar + "+2:" + fields)
	if _, ok := NativeStructFields(aligned); !ok {
		t.Fatal("valid mixed alignment descriptor was rejected")
	}
	m := Module{Functions: []Function{{Result: aligned}}}
	code := emitCPPNativeAggregateTypes(m)
	for _, want := range []string{"consteval std::uint64_t kir_strictest_native_alignment", "struct alignas(kir_strictest_native_alignment<4ULL, 32ULL>())",
		"alignas(kir_strictest_native_alignment<1ULL, alignof(std::uint64_t), 2ULL>()) std::uint32_t value;",
		"alignof(decltype(value)) <= kir_strictest_native_alignment<1ULL, alignof(std::uint64_t), 2ULL>()",
		"alignof(" + cppNativeStructName(aligned) + ") == kir_strictest_native_alignment<4ULL, 32ULL>()"} {
		if !strings.Contains(code, want) {
			t.Fatalf("combined alignment %q missing from C++:\n%s", want, code)
		}
	}
}

func TestNativeStructTypeAlignmentDescriptor(t *testing.T) {
	const provider = Type(`native-struct:Provider:align=32,0:[{"name":"tag","type":"u8"}]`)
	scalar := "@" + hex.EncodeToString([]byte(TypeU16))
	array := "@" + hex.EncodeToString([]byte(ArrayType(2, provider)))
	const fields = `[{"name":"tag","type":"u8"}]`
	descriptor := func(align string) Type { return Type("native-struct:Aligned:align=" + align + ":" + fields) }
	aligned := descriptor(array + "," + scalar)
	if _, _, ok := nativeStructDescriptor(aligned); !ok {
		t.Fatal("invalid type-based alignment")
	}
	for _, invalid := range []string{"@", "@7", "@XYZ", "@626F6F6C", "@766f6964", "@" + hex.EncodeToString([]byte(ArrayType(0, TypeU8)))} {
		if _, _, ok := nativeStructDescriptor(descriptor("0," + invalid)); ok {
			t.Errorf("accepted invalid alignment %q", invalid)
		}
	}
	code := emitCPPNativeAggregateTypes(Module{Functions: []Function{{Result: aligned}}})
	providerDeclaration := strings.Index(code, "struct alignas(32ULL) "+cppNativeStructName(provider))
	consumerDeclaration := strings.Index(code, "struct alignas(alignof(std::array<"+cppNativeStructName(provider)+", 2>))")
	if providerDeclaration < 0 || consumerDeclaration <= providerDeclaration || !strings.Contains(code, "alignas(alignof(std::uint16_t)) std::uint8_t tag") {
		t.Fatalf("incorrect alignment dependency order or native syntax:\n%s", code)
	}
}
