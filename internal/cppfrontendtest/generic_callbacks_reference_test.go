package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenCallbackApply[T, U any](callback func(T) U, value T) U { return callback(value) }
func handwrittenCallbackTwice[T any](callback func(T) T, value T) T    { return callback(callback(value)) }
func handwrittenCallbackKeep[T any](callback func(T) T) func(T) T      { return callback }
func handwrittenCallbackRows[T, U any](callback func(T) U, values [2]T) [2]U {
	return [2]U{callback(values[0]), callback(values[1])}
}

func handwrittenGenericCallbacks[T comparable](a, b, z T, flag bool) string {
	id := func(v T) T { return v }
	zero := func(T) T { return z }
	second := func(_ T, v T) T { return v }
	invoke := func(callback func(T, T) T, x, y T) T { return callback(x, y) }
	original := [2]T{a, b}
	mapped := handwrittenCallbackRows(id, original)
	zeros := handwrittenCallbackRows(zero, original)
	changed := handwrittenCallbackRows(id, original)
	changed[0] = b
	chosen := zero
	if flag {
		chosen = id
	}
	cell := func(v handwrittenRecordCell[T]) handwrittenRecordCell[T] { return v }
	nest := func(callback func(func(T) T) func(T) T, inner func(T) T, value T) T { return callback(inner)(value) }
	forward := func(callback func(T) T, value T) T { return handwrittenCallbackKeep(callback)(value) }
	// Go supplies the function types explicitly where source type defaults apply.
	restored := handwrittenCallbackKeep(zero)
	callbacks := append([]func(T) T{}, id)
	explicit := second
	var missing func(T) T
	fallback := handwrittenCallbackKeep(missing)
	if fallback == nil {
		fallback = id
	}
	if missing != nil {
		missing(a)
	}
	nested := append([]func(func(T) T) func(T) T{}, handwrittenCallbackKeep[T])
	clone := func(values []T) []T { return append([]T(nil), values...) }
	vector := clone([]T{a, b})
	values := []T{handwrittenCallbackApply(id, a), handwrittenCallbackApply(zero, a), handwrittenCallbackTwice(zero, a), handwrittenCallbackKeep(id)(a), chosen(a), invoke(second, a, b), mapped[0], mapped[1], zeros[0], zeros[1], cell(handwrittenRecordCell[T]{a}).value, nest(handwrittenCallbackKeep[T], zero, a), forward(id, a), restored(a), callbacks[0](b), explicit(a, b), changed[0], original[0], original[1], mapped[0], fallback(a), nested[0](zero)(a), vector[0], vector[1]}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}

func genericCallbackExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b, z := f.values(x)[0].value, f.values(y)[0].value, f.values(x)[1].value
	switch v := a.(type) {
	case int8:
		return handwrittenGenericCallbacks(v, b.(int8), z.(int8), flag)
	case int16:
		return handwrittenGenericCallbacks(v, b.(int16), z.(int16), flag)
	case int32:
		return handwrittenGenericCallbacks(v, b.(int32), z.(int32), flag)
	case int64:
		return handwrittenGenericCallbacks(v, b.(int64), z.(int64), flag)
	case uint8:
		return handwrittenGenericCallbacks(v, b.(uint8), z.(uint8), flag)
	case uint16:
		return handwrittenGenericCallbacks(v, b.(uint16), z.(uint16), flag)
	case uint32:
		return handwrittenGenericCallbacks(v, b.(uint32), z.(uint32), flag)
	case uint64:
		return handwrittenGenericCallbacks(v, b.(uint64), z.(uint64), flag)
	case float32:
		return handwrittenGenericCallbacks(v, b.(float32), z.(float32), flag)
	case float64:
		return handwrittenGenericCallbacks(v, b.(float64), z.(float64), flag)
	case bool:
		return handwrittenGenericCallbacks(v, b.(bool), z.(bool), flag)
	case string:
		return handwrittenGenericCallbacks(v, b.(string), z.(string), flag)
	}
	panic("unexpected callback test type")
}
