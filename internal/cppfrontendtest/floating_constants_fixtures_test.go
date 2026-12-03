package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

type floatingConstantCase struct {
	typ, expression string
	want            uint64
}

func floatingConstantBits[T ~float32 | ~float64](value T) uint64 {
	if math.IsNaN(float64(value)) {
		return ^uint64(0)
	}
	if v, ok := any(value).(float32); ok {
		return uint64(math.Float32bits(v))
	}
	return math.Float64bits(float64(value))
}
func floatingConstantOperand[T ~float32 | ~float64](value T) string {
	if v, ok := any(value).(float32); ok {
		return fmt.Sprintf("bitCast<float32>(uint32(%d))", math.Float32bits(v))
	}
	return fmt.Sprintf("bitCast<float64>(uint64(%d))", math.Float64bits(float64(value)))
}
func floatingConstantPair[T ~float32 | ~float64](a, b T, typ string) []floatingConstantCase {
	l, r := floatingConstantOperand(a), floatingConstantOperand(b)
	var out []floatingConstantCase
	for _, item := range []struct {
		op    string
		value T
	}{{"+", a + b}, {"-", a - b}, {"*", a * b}, {"/", a / b}} {
		out = append(out, floatingConstantCase{typ, l + item.op + r, floatingConstantBits(item.value)})
	}
	for _, item := range []struct {
		op    string
		value bool
	}{{"<", a < b}, {"<=", a <= b}, {">", a > b}, {">=", a >= b}, {"==", a == b}, {"!=", a != b}} {
		var want uint64
		if item.value {
			want = 1
		}
		out = append(out, floatingConstantCase{"uint64", "(" + l + item.op + r + ")?uint64(1):uint64(0)", want})
	}
	for _, item := range []struct {
		op    string
		value T
	}{{"min", min(a, b)}, {"max", max(a, b)}} {
		out = append(out, floatingConstantCase{typ, item.op + "(" + l + "," + r + ")", floatingConstantBits(item.value)})
	}
	return out
}
func floatingConstantInteger[I ~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64](typ string) []floatingConstantCase {
	seeds := []uint64{0, 1, 127, 255, 1<<24 - 1, 1<<24 + 1, 1<<53 + 1, 1 << 63, 1<<63 + 1<<39 + 1, ^uint64(0)}
	var out []floatingConstantCase
	for _, seed := range seeds {
		v := I(seed)
		source := fmt.Sprintf("%s(%d)", typ, v)
		out = append(out, floatingConstantCase{"float32", "float32(" + source + ")", floatingConstantBits(float32(v))}, floatingConstantCase{"float64", "float64(" + source + ")", floatingConstantBits(float64(v))})
	}
	return out
}
func floatingConstantCases() []floatingConstantCase {
	bits32 := []uint32{0, 0x80000000, 1, 0x80000001, 0x007fffff, 0x00800000, 0x3f800000, 0xbf800000, 0x3f000000, 0x4b800001, 0x7f7fffff, 0xff7fffff, 0x7f800000, 0xff800000, 0x7fc12345, 0xffc12345}
	bits64 := []uint64{0, 1 << 63, 1, 1<<63 | 1, 0x000fffffffffffff, 0x0010000000000000, 0x3ff0000000000000, 0xbff0000000000000, 0x3fe0000000000000, 0x4340000000000001, 0x7fefffffffffffff, 0xffefffffffffffff, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8123456789abc, 0xfff8123456789abc}
	var out []floatingConstantCase
	for i := range bits32 {
		a, b := math.Float32frombits(bits32[i]), math.Float32frombits(bits32[(i+1)%len(bits32)])
		out = append(out, floatingConstantPair(a, b, "float32")...)
		x, y := math.Float64frombits(bits64[i]), math.Float64frombits(bits64[(i+1)%len(bits64)])
		out = append(out, floatingConstantPair(x, y, "float64")...)
	}
	random := rand.New(rand.NewSource(418259))
	for i := 0; i < 16; i++ {
		out = append(out, floatingConstantPair(math.Float32frombits(random.Uint32()), math.Float32frombits(random.Uint32()), "float32")...)
		out = append(out, floatingConstantPair(math.Float64frombits(random.Uint64()), math.Float64frombits(random.Uint64()), "float64")...)
	}
	for i := range bits32 {
		for _, item := range []struct {
			typ, integer, operand string
			bits                  uint64
			value                 float64
		}{
			{"float32", "uint32", floatingConstantOperand(math.Float32frombits(bits32[i])), uint64(bits32[i]), float64(math.Float32frombits(bits32[i]))},
			{"float64", "uint64", floatingConstantOperand(math.Float64frombits(bits64[i])), bits64[i], math.Float64frombits(bits64[i])},
		} {
			out = append(out, floatingConstantCase{"uint64", "uint64(bitCast<" + item.integer + ">(" + item.operand + "))", item.bits})
			var flags uint64
			if !math.IsNaN(item.value) && !math.IsInf(item.value, 0) {
				flags |= 1
			}
			if math.IsNaN(item.value) {
				flags |= 2
			}
			if math.IsInf(item.value, 0) {
				flags |= 4
			}
			if math.Signbit(item.value) {
				flags |= 8
			}
			expression := "(isFinite(" + item.operand + ")?uint64(1):uint64(0))|(isNaN(" + item.operand + ")?uint64(2):uint64(0))|(isInfinite(" + item.operand + ")?uint64(4):uint64(0))|(signBit(" + item.operand + ")?uint64(8):uint64(0))"
			out = append(out, floatingConstantCase{"uint64", expression, flags}, floatingConstantCase{item.typ, "-" + item.operand, func() uint64 {
				if item.typ == "float32" {
					return floatingConstantBits(-float32(item.value))
				}
				return floatingConstantBits(-item.value)
			}()})
		}
		a, b := math.Float32frombits(bits32[i]), math.Float64frombits(bits64[i])
		out = append(out, floatingConstantCase{"float64", "float64(" + floatingConstantOperand(a) + ")", floatingConstantBits(float64(a))}, floatingConstantCase{"float32", "float32(" + floatingConstantOperand(b) + ")", floatingConstantBits(float32(b))})
	}

	// Binary64 values straddling binary32 rounding ties and overflow, including
	// subnormal halfway cases. The source receives their exact representations.
	for _, center := range []float64{1 + math.Ldexp(1, -24), math.Ldexp(1, -150), float64(math.MaxFloat32), math.Ldexp(2-math.Ldexp(1, -24), 127)} {
		for _, value := range []float64{math.Nextafter(center, math.Inf(-1)), center, math.Nextafter(center, math.Inf(1))} {
			for _, sign := range []float64{1, -1} {
				v := value * sign
				out = append(out, floatingConstantCase{"float32", "float32(" + floatingConstantOperand(v) + ")", floatingConstantBits(float32(v))})
			}
		}
	}
	out = append(out, floatingConstantInteger[int8]("int8")...)
	out = append(out, floatingConstantInteger[int16]("int16")...)
	out = append(out, floatingConstantInteger[int32]("int32")...)
	out = append(out, floatingConstantInteger[int64]("int64")...)
	out = append(out, floatingConstantInteger[uint8]("uint8")...)
	out = append(out, floatingConstantInteger[uint16]("uint16")...)
	out = append(out, floatingConstantInteger[uint32]("uint32")...)
	out = append(out, floatingConstantInteger[uint64]("uint64")...)
	for _, item := range []struct {
		typ, text string
		value     float64
	}{{"float32", "0.1", float64(float32(0.1))}, {"float64", "0.1", 0.1}, {"float32", "-0.0", math.Copysign(0, -1)}, {"float64", "-0.0", math.Copysign(0, -1)}, {"float32", "1.401298464324817e-45", float64(math.SmallestNonzeroFloat32)}, {"float64", "4.9406564584124654e-324", math.SmallestNonzeroFloat64}} {
		want := floatingConstantBits(item.value)
		if item.typ == "float32" {
			want = floatingConstantBits(float32(item.value))
		}
		out = append(out, floatingConstantCase{item.typ, item.text, want})
	}
	return out
}
func floatingConstantsProgram() (string, []floatingConstantCase) {
	cases := floatingConstantCases()
	var source strings.Builder
	for i, tc := range cases {
		if tc.typ == "uint64" {
			fmt.Fprintf(&source, "const C%d:uint64=%s;", i, tc.expression)
			continue
		}
		integer := "uint64"
		if tc.typ == "float32" {
			integer = "uint32"
		}
		fmt.Fprintf(&source, "const F%d:%s=%s;const C%d:uint64=isNaN(F%d)?uint64(%s):uint64(bitCast<%s>(F%d));", i, tc.typ, tc.expression, i, i, strconv.FormatUint(^uint64(0), 10), integer, i)
	}
	source.WriteString("function Evaluate(index:int64):uint64{switch(index){")
	for i := range cases {
		fmt.Fprintf(&source, "case %d:return C%d;", i, i)
	}
	source.WriteString("default:return uint64(0);}}function result():int64{return 42;}")
	return source.String(), cases
}
