package cppfrontendtest

import (
	"fmt"
	"strings"
)

const enumBitObservations = 24

func enumBitSource() string {
	var out strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, `type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.source)
		out.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Bits$N(x:uint64,y:uint64):[24]uint64{
 const v=enumFromValue<E$N>($T(x));const n=int64(y);const ceil=tryBitCeil(v);
 return [uint64(popcount(v)),uint64(countLeadingZeros(v)),uint64(countTrailingZeros(v)),uint64(bitWidth(v)),uint64(enumValue(bitFloor(v))),hasSingleBit(v)?1:0,
 uint64(enumValue(rotateLeft(v,n))),uint64(enumValue(rotateRight(v,n))),uint64(enumValue(reverseBits(v))),uint64(enumValue(reverseBytes(v))),ceil.ok?1:0,uint64(enumValue(ceil.value)),
 uint64(enumValue(rotateRight(rotateLeft(v,n),n))),uint64(enumValue(reverseBits(reverseBits(v)))),uint64(enumValue(reverseBytes(reverseBytes(v)))),
 uint64(enumValue(rotateLeft(v,int8(y)))),uint64(enumValue(rotateRight(v,int16(y)))),uint64(enumValue(rotateLeft(v,int32(y)))),uint64(enumValue(rotateRight(v,int64(y)))),
 uint64(enumValue(rotateLeft(v,uint8(y)))),uint64(enumValue(rotateRight(v,uint16(y)))),uint64(enumValue(rotateLeft(v,uint32(y)))),uint64(enumValue(rotateRight(v,uint64(y)))),uint64(popcount(rotateLeft(v,n)))];
}`))
	}
	fmt.Fprintf(&out, `function Evaluate(x:uint64,y:uint64):[%d]uint64{return [`, len(enumProfiles)*enumBitObservations)
	for i, p := range enumProfiles {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "...Bits%s(x,y)", p.name)
	}
	out.WriteString(`];}function result():int64{return 42;}`)
	return out.String()
}

func enumBitInputs() [][2]uint64 {
	rows := append([][2]uint64(nil), enumFlagInputs()...)
	counts := []int64{-9223372036854775808, -129, -65, -64, -33, -9, -8, -1, 0, 1, 7, 8, 31, 64, 129, 9223372036854775807}
	for value := uint64(0); value < 256; value++ {
		for _, count := range counts {
			rows = append(rows, [2]uint64{value, uint64(count)})
		}
	}
	return rows
}
