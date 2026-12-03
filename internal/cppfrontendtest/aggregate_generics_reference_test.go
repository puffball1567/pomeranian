package cppfrontendtest

import (
	"fmt"
	"strings"
)

type handwrittenAggregate[T comparable] struct {
	value T
	rows  [2]T
}

func handwrittenAggregateCopy[V comparable](value V) V    { return value }
func handwrittenAggregatePair[V comparable](value V) [2]V { return [2]V{value, value} }
func handwrittenAggregateSame[V comparable](a, b V) bool  { return a == b }
func handwrittenAggregateChoose[V comparable](a, b V, flag bool) V {
	if flag {
		return a
	}
	return b
}

func handwrittenAggregateGenerics[T comparable](a, b T, flag bool) string {
	packed := handwrittenAggregate[T]{a, [2]T{a, b}}
	copied, paired := handwrittenAggregateCopy(packed), handwrittenAggregatePair(packed)
	other := handwrittenAggregate[T]{b, [2]T{b, a}}
	selected := handwrittenAggregateChoose(packed, other, flag)
	changed := handwrittenAggregateCopy(selected)
	changed.rows[0], changed.value = b, b
	nested := handwrittenAggregateCopy(struct {
		inner handwrittenAggregate[T]
		row   [2]handwrittenAggregate[T]
	}{packed, [2]handwrittenAggregate[T]{packed, selected}})
	forwarded := handwrittenAggregateCopy([2]handwrittenAggregate[T]{packed, other})
	// Go spells type defaults explicitly. Construct and copy the equivalent
	// owning sequences instead of deriving expectations from generated types.
	one := append([]handwrittenRecordCell[T]{}, handwrittenRecordCell[T]{a})
	two := append([]struct {
		inner handwrittenRecordCell[T]
		pair  [2]T
	}{}, struct {
		inner handwrittenRecordCell[T]
		pair  [2]T
	}{handwrittenRecordCell[T]{b}, [2]T{a, b}})
	defaultCopy := handwrittenAggregateCopy(one[0])
	defaultCopy.value = b
	partial := append([]handwrittenRecordCell[T]{}, handwrittenRecordCell[T]{b})
	callback := func(_ T) []handwrittenRecordCell[T] { return nil }
	fromCallback := append(callback(a), handwrittenRecordCell[T]{b})[0].value
	values := []T{a, b, packed.value, copied.value, paired[0].value, paired[1].rows[1], selected.value, selected.rows[1], changed.value, changed.rows[0], packed.rows[0], selected.rows[0], nested.inner.value, nested.row[1].rows[1], forwarded[0].value, forwarded[1].value, one[0].value, defaultCopy.value, two[0].inner.value, two[0].pair[0], two[0].pair[1], partial[0].value, fromCallback}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	for _, v := range []bool{handwrittenAggregateSame(packed, packed), handwrittenAggregateSame(packed, handwrittenAggregate[T]{b, [2]T{a, b}}), handwrittenAggregateSame([2]handwrittenAggregate[T]{packed, packed}, [2]handwrittenAggregate[T]{packed, packed}), handwrittenAggregateSame([0]T{}, [0]T{})} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}

func aggregateGenericExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenAggregateGenerics(v, b.(int8), flag)
	case int16:
		return handwrittenAggregateGenerics(v, b.(int16), flag)
	case int32:
		return handwrittenAggregateGenerics(v, b.(int32), flag)
	case int64:
		return handwrittenAggregateGenerics(v, b.(int64), flag)
	case uint8:
		return handwrittenAggregateGenerics(v, b.(uint8), flag)
	case uint16:
		return handwrittenAggregateGenerics(v, b.(uint16), flag)
	case uint32:
		return handwrittenAggregateGenerics(v, b.(uint32), flag)
	case uint64:
		return handwrittenAggregateGenerics(v, b.(uint64), flag)
	case float32:
		return handwrittenAggregateGenerics(v, b.(float32), flag)
	case float64:
		return handwrittenAggregateGenerics(v, b.(float64), flag)
	case bool:
		return handwrittenAggregateGenerics(v, b.(bool), flag)
	case string:
		return handwrittenAggregateGenerics(v, b.(string), flag)
	}
	panic("unexpected aggregate forwarding test type")
}
