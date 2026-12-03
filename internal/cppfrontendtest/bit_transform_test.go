package cppfrontendtest

import (
	"fmt"
	"math/bits"
	"strings"
	"testing"
)

const bitTransformSource = `function Evaluate(x:int64):int64{
 const a=uint8(x);const b=uint16(x);const c=uint32(x);const d=uint64(x);
 const r8=rotateLeft(a,x)^rotateRight(a,uint64(x))^reverseBits(a)^reverseBytes(a);
 const r16=rotateLeft(b,x)^rotateRight(b,uint64(x))^reverseBits(b)^reverseBytes(b);
 const r32=rotateLeft(c,x)^rotateRight(c,uint64(x))^reverseBits(c)^reverseBytes(c);
 const r64=rotateLeft(d,x)^rotateRight(d,uint64(x))^reverseBits(d)^reverseBytes(d);
 reverseBytes(d);
 const cb=(v:uint64):uint64=>reverseBytes(reverseBits(v));
 return int64(r8)+int64(r16)+int64(r32)+int64(r64)+int64(cb(d));
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendBitTransformDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, bitTransformSource, func(x int64) int64 {
		a, b, c, d := uint8(x), uint16(x), uint32(x), uint64(x)
		r8 := bits.RotateLeft8(a, int(x%8)) ^ bits.RotateLeft8(a, -int(d%8)) ^ bits.Reverse8(a) ^ a
		r16 := bits.RotateLeft16(b, int(x%16)) ^ bits.RotateLeft16(b, -int(d%16)) ^ bits.Reverse16(b) ^ bits.ReverseBytes16(b)
		r32 := bits.RotateLeft32(c, int(x%32)) ^ bits.RotateLeft32(c, -int(d%32)) ^ bits.Reverse32(c) ^ bits.ReverseBytes32(c)
		r64 := bits.RotateLeft64(d, int(x%64)) ^ bits.RotateLeft64(d, -int(d%64)) ^ bits.Reverse64(d) ^ bits.ReverseBytes64(d)
		return int64(r8) + int64(r16) + int64(r32) + int64(r64) + int64(bits.ReverseBytes64(bits.Reverse64(d)))
	})
}

func TestCPPFrontendBitTransformCounts(t *testing.T) {
	for _, width := range []int{8, 16, 32, 64} {
		source := fmt.Sprintf(`function Evaluate(x:int64):int64{const v=uint%d(x);return int64(rotateLeft(v,int8(-128)))+int64(rotateRight(v,int16(-32768)))+int64(rotateLeft(v,int32(-2147483648)))+int64(rotateRight(v,int64(-9223372036854775808)))+int64(rotateLeft(v,uint64(18446744073709551615)))+int64(rotateRight(v,-1));}function result():int64{return Evaluate(5);}`, width)
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			checkScalarLoopDifferential(t, source, func(x int64) int64 {
				var mask uint64 = ^uint64(0)
				if width < 64 {
					mask = (uint64(1) << width) - 1
				}
				v := uint64(x) & mask
				rot := func(k int) uint64 {
					k %= width
					if k < 0 {
						k += width
					}
					if k == 0 {
						return v
					}
					return ((v << k) | (v >> (width - k))) & mask
				}
				return int64(v)*4 + int64(rot(width-1)) + int64(rot(1))
			})
		})
	}
}

func TestCPPFrontendBitTransformRejections(t *testing.T) {
	for _, expr := range []string{`rotateLeft(1,2)`, `rotateRight(uint8(1),true)`, `rotateLeft(uint8(1))`, `rotateLeft(uint8(1),1,2)`, `reverseBits(int8(-1))`, `reverseBytes([1])`, `reverseBytes(uint8(1),2)`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{return int64(`+expr+`);}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid transform: %s", expr)
		}
	}
}

func TestCPPFrontendBitTransformSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Value():uint64{return 1;}function Count():int64{return -1;}function result():int64{return int64(rotateLeft(Value(),Count()));}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatal("argument duplicated")
	}
}

func TestCPPFrontendBitTransformTraps(t *testing.T) {
	for _, expr := range []string{`rotateLeft(uint64(1/0),1)`, `rotateRight(uint8(1),1/0)`, `reverseBytes(uint32(1/0))`} {
		t.Run(expr, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{return int64(`+expr+`);}`) })
	}
}
