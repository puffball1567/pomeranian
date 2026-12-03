package cppfrontendtest

import (
	"fmt"
	"strings"
)

const enumFlagAlias = `type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;`

func enumFlagSource() string {
	var b strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&b, `type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.source)
		s := `function Flags$N(x:uint64,y:uint64):[13]uint64{
 const a=enumFromValue<E$N>($T(x));const b=enumFromValue<E$N>($T(y));const zero=enumFromValue<E$N>($T(0));
 return [uint64(enumValue(enumOr(a,b))),uint64(enumValue(enumAnd(a,b))),uint64(enumValue(enumXor(a,b))),uint64(enumValue(enumNot(a))),uint64(enumValue(enumWithout(a,b))),enumHasAll(a,b)?1:0,enumHasAny(a,b)?1:0,enumHasAll(a,zero)?1:0,enumHasAny(a,zero)?1:0,uint64(enumValue(enumWithout(enumOr(a,b),b))),uint64(enumValue(enumXor(enumXor(a,b),b))),uint64(enumValue(enumNot(enumNot(a)))),uint64(enumValue(enumAnd(enumNot(a),b)))];}`
		b.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(s))
	}
	b.WriteString(`function Evaluate(x:uint64,y:uint64):[104]uint64{return [`)
	for i, p := range enumProfiles {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "...Flags%s(x,y)", p.name)
	}
	b.WriteString(`];}function result():int64{return 42;}`)
	return b.String()
}
func enumFlagInputs() [][2]uint64 {
	rows := append([][2]uint64(nil), nestedStorageInputs()...)
	critical := []uint64{0, 1, 127, 128, 255, 32767, 32768, 65535, 1 << 31, (1 << 32) - 1, 1 << 32, 1 << 63, ^uint64(0), 0x5555555555555555, 0xaaaaaaaaaaaaaaaa, (1 << 63) - 1}
	for _, a := range critical {
		for _, b := range critical {
			rows = append(rows, [2]uint64{a, b})
		}
	}
	return rows
}

type enumFlagInteger interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Native Go typed-integer bit operations independently supply width, signed
// complement, mask membership and reconstruction expectations.
func enumFlagGo[T enumFlagInteger](x, y uint64) []uint64 {
	a, b := T(x), T(y)
	truth := func(v bool) uint64 {
		if v {
			return 1
		}
		return 0
	}
	return []uint64{uint64(a | b), uint64(a & b), uint64(a ^ b), uint64(^a), uint64(a &^ b), truth(a&b == b), truth(a&b != 0), 1, 0, uint64((a | b) &^ b), uint64((a ^ b) ^ b), uint64(^(^a)), uint64((^a) & b)}
}

var enumFlagOracles = []func(uint64, uint64) []uint64{enumFlagGo[int8], enumFlagGo[int16], enumFlagGo[int32], enumFlagGo[int64], enumFlagGo[uint8], enumFlagGo[uint16], enumFlagGo[uint32], enumFlagGo[uint64]}
