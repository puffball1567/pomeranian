package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

type snapshotArgumentLeaf struct{ tag, sourceType, cppType string }

var snapshotArgumentLeaves = []snapshotArgumentLeaf{
	{"Bool", "boolean", "bool"}, {"I8", "int8", "std::int8_t"}, {"U8", "uint8", "std::uint8_t"},
	{"I16", "int16", "std::int16_t"}, {"U16", "uint16", "std::uint16_t"}, {"I32", "int32", "std::int32_t"},
	{"U32", "uint32", "std::uint32_t"}, {"I64", "int64", "std::int64_t"}, {"U64", "uint64", "std::uint64_t"},
	{"F32", "float32", "float"}, {"F64", "float64", "double"}, {"Mode", "Mode", "snapshot_arguments::Mode"},
}

func (p snapshotArgumentLeaf) sourceSeed(seed string) string {
	seed = "(" + seed + ")"
	switch p.tag {
	case "Bool":
		return "((" + seed + "&uint64(1))!=uint64(0))"
	case "Mode":
		return "enumFromValue<Mode>(uint8(" + seed + "%uint64(4)))"
	case "F32":
		return "FromF32(uint32(" + seed + "))"
	case "F64":
		return "FromF64(" + seed + ")"
	}
	return p.sourceType + "(" + seed + ")"
}
func (p snapshotArgumentLeaf) sourceWord(value string) string {
	switch p.tag {
	case "Bool":
		return "(" + value + "?uint64(1):uint64(0))"
	case "Mode":
		return "uint64(enumValue(" + value + "))"
	case "F32":
		return "uint64(BitsF32(" + value + "))"
	case "F64":
		return "BitsF64(" + value + ")"
	}
	return "uint64(" + value + ")"
}
func (p snapshotArgumentLeaf) cppSeed(seed string) string {
	seed = "(" + seed + ")"
	switch p.tag {
	case "Bool":
		return "((" + seed + "&UINT64_C(1))!=0)"
	case "Mode":
		return "static_cast<snapshot_arguments::Mode>(" + seed + "&UINT64_C(3))"
	case "F32":
		return "std::bit_cast<float>(static_cast<std::uint32_t>(" + seed + "))"
	case "F64":
		return "std::bit_cast<double>(" + seed + ")"
	}
	if strings.HasPrefix(p.tag, "I") {
		return "std::bit_cast<" + p.cppType + ">(static_cast<std::uint" + p.tag[1:] + "_t>(" + seed + "))"
	}
	return "static_cast<" + p.cppType + ">(" + seed + ")"
}
func (p snapshotArgumentLeaf) cppWord(value string) string {
	switch p.tag {
	case "F32":
		return "static_cast<std::uint64_t>(std::bit_cast<std::uint32_t>(" + value + "))"
	case "F64":
		return "std::bit_cast<std::uint64_t>(" + value + ")"
	}
	return "static_cast<std::uint64_t>(" + value + ")"
}
func snapshotArgumentWord(kind int, n uint64) uint64 {
	switch kind {
	case 0:
		return n & 1
	case 1:
		return uint64(int64(int8(n)))
	case 2:
		return uint64(uint8(n))
	case 3:
		return uint64(int64(int16(n)))
	case 4:
		return uint64(uint16(n))
	case 5:
		return uint64(int64(int32(n)))
	case 6:
		return uint64(uint32(n))
	case 7:
		return uint64(int64(n))
	case 8:
		return n
	case 9:
		return uint64(math.Float32bits(math.Float32frombits(uint32(n))))
	case 10:
		return math.Float64bits(math.Float64frombits(n))
	case 11:
		return n % 4
	}
	panic("invalid snapshot leaf")
}
func snapshotArgumentInputs() [][2]uint64 {
	seeds := []uint64{0, 1, ^uint64(0), 1 << 63, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 0x7fffffff, 0x80000000, 0xffffffff, 0x7f800000, 0xff800000, 0x7f800001, 0x7fc01234, 0x8000000000000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001, 0x7ff8123400000000, 0x7fefffffffffffff, 0x00800000, 0x0010000000000000}
	out := make([][2]uint64, 0, 512)
	for i, n := range seeds {
		out = append(out, [2]uint64{n, seeds[(i*7+3)%len(seeds)]})
	}
	rng := rand.New(rand.NewSource(39091))
	for len(out) < 512 {
		out = append(out, [2]uint64{rng.Uint64(), rng.Uint64()})
	}
	return out
}
func writeSnapshotArgumentGo(w *strings.Builder, x, y uint64) {
	for kind := range snapshotArgumentLeaves {
		first := snapshotArgumentWord(kind, x)
		for i := 0; i < 3; i++ {
			fmt.Fprint(w, first, " ")
		}
		for i := 0; i < 3; i++ {
			for _, n := range []uint64{x, y, x + y} {
				fmt.Fprint(w, snapshotArgumentWord(kind, n), " ")
			}
		}
	}
	for i := 0; i < 3; i++ {
		for _, n := range []uint64{x, y, x + y, x ^ y} {
			fmt.Fprint(w, n, " ")
		}
	}
	for _, n := range []uint64{x, x, x, y, x + y, x, x, y, x, x + y, y, x, x + y, y} {
		fmt.Fprint(w, n, " ")
	}
	fmt.Fprintln(w, "0 4 4 29 29 ")
}
