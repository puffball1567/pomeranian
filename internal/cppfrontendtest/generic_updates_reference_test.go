package cppfrontendtest

import (
	"math"
	"math/big"
	"reflect"
	"strings"
)

func handwrittenNumericUpdates[T testNumeric](a, b T) []collectionValue {
	original := [2]T{a, b}
	xs := original
	xs[0] += b
	xs[1] -= a
	grid := [2][2]T{original, original}
	grid[0][1] *= a
	if b != T(b-b) {
		grid[1][0] /= b
	}
	type cell struct {
		values [2]T
		value  T
	}
	type state struct {
		cell cell
		tail T
	}
	s := state{cell{original, a}, b}
	s.cell.value += b
	s.cell.values[0] -= b
	s.cell.values[1] *= a
	if b != T(b-b) {
		s.tail /= b
	}
	copy := s
	copy.cell.value -= a
	rows := [2]struct{ v T }{{a}, {b}}
	rows[0].v += b
	rows[1].v *= a
	var out []collectionValue
	for _, v := range []T{xs[0], xs[1], grid[0][1], grid[1][0], s.cell.value, s.cell.values[0], s.cell.values[1], s.tail, copy.cell.value, rows[0].v, rows[1].v, original[0], original[1]} {
		out = append(out, numericConstraintToken(v))
	}
	return out
}

func handwrittenIntegerUpdates[T fixedInteger](a, b T, count int64) []collectionValue {
	xs := [4]T{a, a, a, a}
	xs[0] &= b
	xs[1] |= b
	xs[2] ^= b
	if b != 0 {
		xs[3] %= b
	}
	s := struct{ value, left, right, mask T }{a, a, a, a}
	s.value += b
	s.left <<= count
	s.right >>= count
	s.mask &= b
	var out []collectionValue
	for _, v := range []T{xs[0], xs[1], xs[2], xs[3], s.value, s.left, s.right, s.mask} {
		out = append(out, collectionToken(v))
	}
	return out
}

// Arbitrary precision computes mathematical overflow and saturation without
// native overflow intrinsics, target sign tests or machine-width intermediate sums.
func handwrittenGenericOverflow[T fixedInteger](a, b T) ([]collectionValue, []bool) {
	bits := uint(reflect.TypeOf(a).Bits())
	signed := ^T(0) < T(0)
	mod := new(big.Int).Lsh(big.NewInt(1), bits)
	limit := new(big.Int).Set(mod)
	minimum := new(big.Int)
	if signed {
		limit.Rsh(limit, 1)
		minimum.Neg(limit)
	}
	maximum := new(big.Int).Sub(limit, big.NewInt(1))
	toBig := func(v T) *big.Int {
		if signed {
			return big.NewInt(int64(v))
		}
		return new(big.Int).SetUint64(uint64(v))
	}
	fromBig := func(v *big.Int) collectionValue {
		if signed {
			return collectionToken(T(v.Int64()))
		}
		return collectionToken(T(v.Uint64()))
	}
	var wrapped, saturated []collectionValue
	var flags []bool
	for _, operation := range []func(*big.Int, *big.Int, *big.Int) *big.Int{(*big.Int).Add, (*big.Int).Sub, (*big.Int).Mul} {
		v := operation(new(big.Int), toBig(a), toBig(b))
		flags = append(flags, v.Cmp(minimum) < 0 || v.Cmp(maximum) > 0)
		w := new(big.Int).Mod(v, mod)
		if signed && w.Cmp(limit) >= 0 {
			w.Sub(w, mod)
		}
		wrapped = append(wrapped, fromBig(w))
		if v.Cmp(minimum) < 0 {
			v.Set(minimum)
		} else if v.Cmp(maximum) > 0 {
			v.Set(maximum)
		}
		saturated = append(saturated, fromBig(v))
	}
	return append(wrapped, saturated...), flags
}

func writeGenericIntegerUpdates[T fixedInteger](out *strings.Builder, a, b T, count int64) {
	values := handwrittenNumericUpdates(a, b)
	bits := handwrittenIntegerUpdates(a, b, count)
	values = append(values, bits...)
	values = append(values, bits...)
	safe, flags := handwrittenGenericOverflow(a, b)
	values = append(values, safe...)
	values = append(values, safe...)
	writeCollection(out, values)
	for i := 0; i < 2; i++ {
		for _, flag := range flags {
			out.WriteString(collectionToken(flag).token + " ")
		}
	}
}

func genericUpdateExpected(out *strings.Builder, row [2]uint64, count int64) {
	a, b := row[0], row[1]
	writeGenericIntegerUpdates(out, int8(a), int8(b), count)
	writeGenericIntegerUpdates(out, int16(a), int16(b), count)
	writeGenericIntegerUpdates(out, int32(a), int32(b), count)
	writeGenericIntegerUpdates(out, int64(a), int64(b), count)
	writeGenericIntegerUpdates(out, uint8(a), uint8(b), count)
	writeGenericIntegerUpdates(out, uint16(a), uint16(b), count)
	writeGenericIntegerUpdates(out, uint32(a), uint32(b), count)
	writeGenericIntegerUpdates(out, a, b, count)
	x := handwrittenNumericUpdates(math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b)))
	y := handwrittenNumericUpdates(math.Float64frombits(a), math.Float64frombits(b))
	writeCollection(out, append(append([]collectionValue{}, x...), x...))
	writeCollection(out, append(append([]collectionValue{}, y...), y...))
	out.WriteByte('\n')
}
