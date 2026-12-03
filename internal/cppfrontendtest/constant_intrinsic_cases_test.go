package cppfrontendtest

import (
	"fmt"
	"math/big"
	"math/bits"
	"strings"
)

func constantBitCases() []constantExpressionCase {
	var cases []constantExpressionCase
	for _, width := range []int{8, 16, 32, 64} {
		typ := fmt.Sprintf("uint%d", width)
		top := uint64(1) << (width - 1)
		maximum := top | (top - 1)
		for _, value := range []uint64{0, 1, 2, 3, top - 1, top, top + 1, maximum} {
			argument := fmt.Sprintf("%s(%d)", typ, value)
			add := func(result, operation string, want uint64) {
				cases = append(cases, constantExpressionCase{result, operation + "(" + argument + ")", int64(want)})
			}
			add("int64", "popcount", uint64(bits.OnesCount64(value)))
			add("int64", "countLeadingZeros", uint64(width-bits.Len64(value)))
			trailing := bits.TrailingZeros64(value)
			if value == 0 {
				trailing = width
			}
			add("int64", "countTrailingZeros", uint64(trailing))
			add("int64", "bitWidth", uint64(bits.Len64(value)))
			var floor, single uint64
			if value != 0 {
				floor = uint64(1) << (bits.Len64(value) - 1)
			}
			if value != 0 && value&(value-1) == 0 {
				single = 1
			}
			add(typ, "bitFloor", floor)
			add("boolean", "hasSingleBit", single)
			if value <= top {
				add(typ, "bitCeil", bitCeilOracle(value))
			}
			add(typ, "reverseBits", bits.Reverse64(value)>>(64-width))
			add(typ, "reverseBytes", bits.ReverseBytes64(value)>>(64-width))
			for _, count := range []struct {
				source string
				value  uint64
			}{
				{"int64(-9223372036854775808)", 1 << 63}, {"int8(-128)", ^uint64(127)},
				{"-65", ^uint64(64)}, {"-1", ^uint64(0)}, {"0", 0}, {"1", 1}, {"65", 65},
				{"uint64(18446744073709551615)", ^uint64(0)},
			} {
				for _, direction := range []string{"rotateLeft", "rotateRight"} {
					shift := int(count.value % uint64(width))
					if direction == "rotateRight" {
						shift = -shift
					}
					var rotated uint64
					switch width {
					case 8:
						rotated = uint64(bits.RotateLeft8(uint8(value), shift))
					case 16:
						rotated = uint64(bits.RotateLeft16(uint16(value), shift))
					case 32:
						rotated = uint64(bits.RotateLeft32(uint32(value), shift))
					case 64:
						rotated = bits.RotateLeft64(value, shift)
					}
					cases = append(cases, constantExpressionCase{typ, direction + "(" + argument + "," + count.source + ")", int64(rotated)})
				}
			}
		}
	}
	return cases
}

// Exact Go big.Int arithmetic is independent of the frontend's fixed-width
// overflow detection. Only the final result is converted to the output width.
func constantArithmeticCases() []constantExpressionCase {
	var cases []constantExpressionCase
	for _, width := range []uint{8, 16, 32, 64} {
		for _, signed := range []bool{false, true} {
			typ := fmt.Sprintf("uint%d", width)
			upper := new(big.Int).Lsh(big.NewInt(1), width)
			lower := new(big.Int)
			if signed {
				typ = fmt.Sprintf("int%d", width)
				upper.Rsh(upper, 1)
				lower.Neg(upper)
			}
			upper.Sub(upper, big.NewInt(1))
			pairs := [][2]string{{"0", "0"}, {"0", "1"}, {"0", upper.String()}, {"1", upper.String()},
				{upper.String(), "1"}, {upper.String(), upper.String()}, {upper.String(), "3"}, {"3", upper.String()},
				{"1", "1"}, {"0", "3"}, {"3", "3"}, {upper.String(), "0"}}
			if signed {
				pairs = [][2]string{{lower.String(), "-1"}, {lower.String(), "1"}, {lower.String(), lower.String()},
					{upper.String(), upper.String()}, {upper.String(), "1"}, {upper.String(), "-1"}, {"0", lower.String()},
					{"0", upper.String()}, {"1", upper.String()}, {"-1", "-1"}, {upper.String(), lower.String()}, {"1", "1"}}
			}
			for _, pair := range pairs {
				a, _ := new(big.Int).SetString(pair[0], 10)
				b, _ := new(big.Int).SetString(pair[1], 10)
				for _, op := range []string{"min", "max", "saturatingAdd", "saturatingSub", "saturatingMul"} {
					result := new(big.Int)
					switch op {
					case "min":
						if a.Cmp(b) < 0 {
							result.Set(a)
						} else {
							result.Set(b)
						}
					case "max":
						if a.Cmp(b) > 0 {
							result.Set(a)
						} else {
							result.Set(b)
						}
					case "saturatingAdd":
						result.Add(a, b)
					case "saturatingSub":
						result.Sub(a, b)
					case "saturatingMul":
						result.Mul(a, b)
					}
					if result.Cmp(lower) < 0 {
						result.Set(lower)
					}
					if result.Cmp(upper) > 0 {
						result.Set(upper)
					}
					want := result.Int64()
					if !signed {
						want = int64(result.Uint64())
					}
					cases = append(cases, constantExpressionCase{typ, fmt.Sprintf("%s(%s(%s),%s(%s))", op, typ, pair[0], typ, pair[1]), want})
				}
			}
		}
	}
	return cases
}

func constantIntrinsicProgram() (string, []constantExpressionCase) {
	cases := append(constantBitCases(), constantArithmeticCases()...)
	cases = append(cases,
		constantExpressionCase{"uint8", "min(12,uint8(4),9,255)", 4},
		constantExpressionCase{"int16", "max(-12,int16(-4),-9,-32768)", -4},
		constantExpressionCase{"uint64", "max(uint64(18446744073709551615))", -1},
		constantExpressionCase{"uint8", "false?bitCeil(uint8(255)):uint8(7)", 7},
		constantExpressionCase{"boolean", "true||(bitCeil(uint8(255))==uint8(0))", 1},
		constantExpressionCase{"boolean", "false&&(bitCeil(uint8(255))==uint8(0))", 0},
		constantExpressionCase{"uint16", "bitCeil(BASE)", 4},
		constantExpressionCase{"uint16", "", 4},
	)
	// Dependency checks use named declarations; the last dependent expression
	// is assigned below so it does not depend on a fixed matrix size.
	cases[len(cases)-1].expression = fmt.Sprintf("max(C%d,uint16(3))", len(cases)-2)
	var source strings.Builder
	source.WriteString("function Evaluate(x:int64):int64{switch(x){")
	for index, test := range cases {
		value := fmt.Sprintf("int64(C%d)", index)
		if test.typ == "boolean" {
			value = fmt.Sprintf("C%d?1:0", index)
		}
		fmt.Fprintf(&source, "case %d:return %s;", index, value)
	}
	source.WriteString("default:return 123;}}")
	for index, test := range cases {
		fmt.Fprintf(&source, "const C%d:%s=%s;", index, test.typ, test.expression)
	}
	source.WriteString("const BASE:uint16=3;function result():int64{return Evaluate(0);}")
	return source.String(), cases
}
