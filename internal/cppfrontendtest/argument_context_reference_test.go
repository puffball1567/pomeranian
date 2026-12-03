package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenArgumentVector[T any](_ T, values []T) []T             { return append([]T{}, values...) }
func handwrittenArgumentChoose[T any](_ T, value T) T                  { return value }
func handwrittenArgumentApply[T any](value T, callback func(T) T) T    { return callback(value) }
func handwrittenArgumentKeep[T any](_ T, callback func(T) T) func(T) T { return callback }
func handwrittenArgumentPrefix[T, U any](seed U, values []U, _ T) []U {
	return handwrittenArgumentVector(seed, values)
}
func handwrittenArgumentMixed[T, U any](seed T, values []T, _ U) []T {
	return handwrittenArgumentVector(seed, values)
}
func handwrittenArgumentCollect[T any](_ T, values ...T) []T { return append([]T{}, values...) }
func handwrittenArgumentForward[T any](value T) T {
	return handwrittenArgumentApply(value, handwrittenReferenceIdentity[T])
}
func handwrittenArgumentFallback[T any](seed T, callback func(T) T) T {
	if callback == nil {
		callback = handwrittenReferenceIdentity[T]
	}
	return callback(seed)
}
func handwrittenArgumentContext[T comparable](a, b, z T, flag bool) string {
	empty := handwrittenArgumentVector(a, []T{})
	values := handwrittenArgumentVector(a, []T{a, b})
	mixed := handwrittenArgumentMixed(a, []T{a, b}, flag)
	prefix := handwrittenArgumentPrefix(a, []T{z, b}, flag)
	explicit := handwrittenArgumentVector[T](a, []T{b, a})
	spread := handwrittenArgumentVector(a, append(append([]T{}, empty...), a, b))
	rest := handwrittenArgumentCollect(a, z, a, b)
	emptyRest := handwrittenArgumentCollect(a)
	changed := handwrittenArgumentVector(a, []T{a, b})
	changed[0] = b
	pair := [2]T{z, b}
	row := struct {
		value T
		pair  [2]T
	}{b, [2]T{a, z}}
	kept := handwrittenArgumentKeep(a, handwrittenReferenceIdentity[T])
	var selected func(T) T
	if flag {
		selected = handwrittenReferenceIdentity[T]
	}
	chosen := handwrittenArgumentKeep(a, selected)
	if chosen == nil {
		chosen = handwrittenReferenceIdentity[T]
	}
	var out strings.Builder
	for _, v := range [][]T{empty, values, mixed, prefix, explicit, spread, rest, emptyRest, changed, handwrittenArgumentVector(a, []T{a})} {
		writeGenericCollectionValues(&out, v)
	}
	for _, v := range []T{handwrittenArgumentChoose(a, z), handwrittenArgumentApply(a, handwrittenReferenceIdentity[T]), kept(b), handwrittenArgumentForward(a), handwrittenArgumentFallback(a, nil), handwrittenArgumentChoose(a, b), row.value, row.pair[0], row.pair[1], pair[0], chosen(pair[1])} {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}
func argumentContextExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b, z := f.values(x)[0].value, f.values(y)[0].value, f.values(x)[1].value
	switch v := a.(type) {
	case int8:
		return handwrittenArgumentContext(v, b.(int8), z.(int8), flag)
	case int16:
		return handwrittenArgumentContext(v, b.(int16), z.(int16), flag)
	case int32:
		return handwrittenArgumentContext(v, b.(int32), z.(int32), flag)
	case int64:
		return handwrittenArgumentContext(v, b.(int64), z.(int64), flag)
	case uint8:
		return handwrittenArgumentContext(v, b.(uint8), z.(uint8), flag)
	case uint16:
		return handwrittenArgumentContext(v, b.(uint16), z.(uint16), flag)
	case uint32:
		return handwrittenArgumentContext(v, b.(uint32), z.(uint32), flag)
	case uint64:
		return handwrittenArgumentContext(v, b.(uint64), z.(uint64), flag)
	case float32:
		return handwrittenArgumentContext(v, b.(float32), z.(float32), flag)
	case float64:
		return handwrittenArgumentContext(v, b.(float64), z.(float64), flag)
	case bool:
		return handwrittenArgumentContext(v, b.(bool), z.(bool), flag)
	case string:
		return handwrittenArgumentContext(v, b.(string), z.(string), flag)
	}
	panic("unsupported argument-context type")
}
