package cppfrontendtest

import (
	"fmt"
	"math/bits"
	"math/rand"
	"strings"
)

func genericBitsInputs() [][2]uint64 {
	var values = []uint64{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 0x55, 0xaa, ^uint64(0)}
	for i := 0; i < 64; i++ {
		p := uint64(1) << i
		values = append(values, p-1, p, p+1)
	}
	counts := []uint64{0, 1, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 0x7fffffff, 0x80000000, 0xffffffff, 0x100000000, 0x7fffffffffffffff, 0x8000000000000000, ^uint64(0) - 1, ^uint64(0)}
	var rows [][2]uint64
	for _, a := range values {
		for _, c := range counts {
			rows = append(rows, [2]uint64{a, c})
		}
	}
	rng := rand.New(rand.NewSource(7141027))
	for i := 0; i < 256; i++ {
		rows = append(rows, [2]uint64{rng.Uint64(), rng.Uint64()})
	}
	return rows
}

// Go's bits package provides independent width-specific native semantics.
func handwrittenGenericBits(a, count uint64, width int) string {
	var out strings.Builder
	mask := ^uint64(0) >> (64 - width)
	a &= mask
	floor := uint64(0)
	if a != 0 {
		floor = uint64(1) << (bits.Len64(a) - 1)
	}
	ceil := func(v uint64) uint64 {
		if v <= 1 {
			return 1
		}
		return uint64(1) << bits.Len64(v-1)
	}
	reverse := func(v uint64) uint64 { return bits.Reverse64(v) >> (64 - width) }
	bytes := func(v uint64) uint64 { return bits.ReverseBytes64(v) >> (64 - width) }
	values := []uint64{floor, ceil(floor), ceil(a >> 1), reverse(a), bytes(a), reverse(reverse(a)), bytes(bytes(a))}
	rotate := func(n int) uint64 {
		switch width {
		case 8:
			return uint64(bits.RotateLeft8(uint8(a), n))
		case 16:
			return uint64(bits.RotateLeft16(uint16(a), n))
		case 32:
			return uint64(bits.RotateLeft32(uint32(a), n))
		default:
			return bits.RotateLeft64(a, n)
		}
	}
	signed := []int64{int64(int8(count)), int64(int16(count)), int64(int32(count)), int64(count)}
	for _, c := range signed {
		n := int(c % int64(width))
		values = append(values, rotate(n), rotate(-n))
	}
	unsigned := []uint64{uint64(uint8(count)), uint64(uint16(count)), uint64(uint32(count)), count, count & mask}
	for _, c := range unsigned {
		n := int(c % uint64(width))
		values = append(values, rotate(n), rotate(-n))
	}
	values = append(values, reverse(a), ceil(floor))
	for _, v := range values {
		fmt.Fprint(&out, v, " ")
	}
	fmt.Fprint(&out, bits.Len64(a), " ", boolDigit(a != 0 && a&(a-1) == 0), " ")
	return out.String()
}
