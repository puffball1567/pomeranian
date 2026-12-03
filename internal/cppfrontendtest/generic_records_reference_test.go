package cppfrontendtest

import (
	"fmt"
	"strings"
)

type handwrittenRecordPair[T, U any] struct {
	first  T
	second U
}

func handwrittenRecordPack[T, U any](a T, b U) handwrittenRecordPair[T, U] {
	return handwrittenRecordPair[T, U]{a, b}
}

func handwrittenRecordSwap[T, U any](p handwrittenRecordPair[T, U]) handwrittenRecordPair[U, T] {
	return handwrittenRecordPack(p.second, p.first)
}

type handwrittenRecordCell[T any] struct{ value T }
type handwrittenRecordState[T any] struct {
	nested handwrittenRecordCell[T]
	rows   [2]handwrittenRecordCell[T]
}

func handwrittenRecordReplace[T comparable](p handwrittenRecordState[T], next T) handwrittenRecordState[T] {
	q := p
	q.nested.value = next
	q.rows[0].value = next
	return q
}

func handwrittenRecordGrid[T comparable](rows [2]handwrittenRecordCell[T]) [2]handwrittenRecordCell[T] {
	return [2]handwrittenRecordCell[T]{rows[1], rows[0]}
}

func handwrittenRecordSnapshot[T comparable](p handwrittenRecordCell[T]) handwrittenRecordCell[T] {
	return p
}

func handwrittenGenericRecords[T comparable](a, b T, flag bool) string {
	pair := handwrittenRecordPack(a, flag)
	swapped := handwrittenRecordSwap(pair)
	forwarded := handwrittenRecordPack(pair.first, pair.second)
	original := handwrittenRecordState[T]{handwrittenRecordCell[T]{a}, [2]handwrittenRecordCell[T]{{a}, {b}}}
	changed := handwrittenRecordReplace(original, b)
	mirror := handwrittenRecordGrid(original.rows)
	defaulted := handwrittenRecordSnapshot(handwrittenRecordCell[T]{a})
	callback := handwrittenRecordSnapshot[T]
	copied := callback(handwrittenRecordCell[T]{b})
	explicit := handwrittenRecordPack(a, b)
	var out strings.Builder
	for _, v := range []T{a, b, pair.first, swapped.second, changed.nested.value, changed.rows[0].value, changed.rows[1].value, original.nested.value, original.rows[0].value, original.rows[1].value, mirror[0].value, mirror[1].value, defaulted.value, copied.value, forwarded.first, explicit.second} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	for _, v := range []bool{handwrittenRecordCell[T]{a} == handwrittenRecordCell[T]{b}, handwrittenRecordCell[T]{a} == handwrittenRecordCell[T]{a}, original.rows == original.rows, pair == pair} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}

func genericRecordExpected(f collectionFixture, x, y uint64) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenGenericRecords(v, b.(int8), x&1 != 0)
	case int16:
		return handwrittenGenericRecords(v, b.(int16), x&1 != 0)
	case int32:
		return handwrittenGenericRecords(v, b.(int32), x&1 != 0)
	case int64:
		return handwrittenGenericRecords(v, b.(int64), x&1 != 0)
	case uint8:
		return handwrittenGenericRecords(v, b.(uint8), x&1 != 0)
	case uint16:
		return handwrittenGenericRecords(v, b.(uint16), x&1 != 0)
	case uint32:
		return handwrittenGenericRecords(v, b.(uint32), x&1 != 0)
	case uint64:
		return handwrittenGenericRecords(v, b.(uint64), x&1 != 0)
	case float32:
		return handwrittenGenericRecords(v, b.(float32), x&1 != 0)
	case float64:
		return handwrittenGenericRecords(v, b.(float64), x&1 != 0)
	case bool:
		return handwrittenGenericRecords(v, b.(bool), x&1 != 0)
	case string:
		return handwrittenGenericRecords(v, b.(string), x&1 != 0)
	}
	panic("unexpected generic record test type")
}
