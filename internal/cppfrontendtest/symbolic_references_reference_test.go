package cppfrontendtest

import (
	"fmt"
	"strings"
)

func handwrittenReferenceIdentity[T any](value T) T           { return value }
func handwrittenReferenceFirst[T any](a, _ T) T               { return a }
func handwrittenReferenceSecond[T any](_ T, b T) T            { return b }
func handwrittenReferenceFactory[T any]() func(T) T           { return handwrittenReferenceIdentity[T] }
func handwrittenReferenceDefault[T, F any](_ T, callback F) F { return callback }

type handwrittenReferenceInteger interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func handwrittenReferenceAdd[T handwrittenReferenceInteger](a, b T) T      { return a + b }
func handwrittenReferenceSubtract[T handwrittenReferenceInteger](a, b T) T { return a - b }
func handwrittenReferenceNumbers[T handwrittenReferenceInteger](a, b T, flag bool) string {
	add := handwrittenReferenceAdd[T]
	sub := handwrittenReferenceSubtract[T]
	selected := sub
	if flag {
		selected = add
	}
	values := [4]T{add(a, b), sub(a, b), selected(a, b), add(sub(a, b), b)}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}

func symbolicReferenceNumericExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenReferenceNumbers(v, b.(int8), flag)
	case int16:
		return handwrittenReferenceNumbers(v, b.(int16), flag)
	case int32:
		return handwrittenReferenceNumbers(v, b.(int32), flag)
	case int64:
		return handwrittenReferenceNumbers(v, b.(int64), flag)
	case uint8:
		return handwrittenReferenceNumbers(v, b.(uint8), flag)
	case uint16:
		return handwrittenReferenceNumbers(v, b.(uint16), flag)
	case uint32:
		return handwrittenReferenceNumbers(v, b.(uint32), flag)
	case uint64:
		return handwrittenReferenceNumbers(v, b.(uint64), flag)
	}
	panic("unexpected symbolic integer reference type")
}

func handwrittenSymbolicReferences[T comparable](a, b T, flag bool) string {
	id := handwrittenReferenceIdentity[T]
	contextual := handwrittenReferenceIdentity[T]
	second := handwrittenReferenceSecond[T]
	keep := handwrittenCallbackKeep[T]
	inferredKeep := handwrittenCallbackKeep[T]
	cell := handwrittenReferenceIdentity[handwrittenRecordCell[T]]
	pair := handwrittenReferenceIdentity[[2]T]
	original := [2]T{a, b}
	copied := pair(original)
	mapped := handwrittenCallbackRows(handwrittenReferenceIdentity[T], original)
	// Source Array<T> has value semantics; copy at this Go slice boundary.
	clone := func(values []T) []T { return append([]T(nil), values...) }
	vector := clone([]T{a, b})
	def := handwrittenReferenceDefault[T, func(T) T]
	makeCallback := handwrittenReferenceFactory[T]
	type wrappedValue struct {
		rows  [2]T
		inner handwrittenRecordCell[T]
	}
	nested := handwrittenReferenceIdentity[wrappedValue]
	wrapped := nested(wrappedValue{original, handwrittenRecordCell[T]{b}})
	selected := handwrittenReferenceSecond[T]
	if flag {
		selected = handwrittenReferenceFirst[T]
	}
	callbacks := append([]func(T) T{}, handwrittenReferenceIdentity[T])
	var missing func(T) T
	fallback := missing
	if fallback == nil {
		fallback = handwrittenReferenceIdentity[T]
	}
	copyCallback := handwrittenReferenceIdentity[func(T) T]
	same := handwrittenReferenceSecond[T]
	changed := pair(original)
	changed[0] = b
	values := []T{id(a), contextual(b), handwrittenReferenceFactory[T]()(a), handwrittenReferenceFactory[T]()(b), second(a, b), keep(id)(a), inferredKeep(id)(b), cell(handwrittenRecordCell[T]{a}).value, copied[0], copied[1], mapped[0], mapped[1], vector[0], vector[1], def(a, id)(b), makeCallback()(a), wrapped.inner.value, selected(a, b), callbacks[0](a), fallback(b), copyCallback(id)(a), same(a, b), changed[0], original[0]}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}

func symbolicReferenceExpected(f collectionFixture, x, y uint64, flag bool) string {
	a, b := f.values(x)[0].value, f.values(y)[0].value
	switch v := a.(type) {
	case int8:
		return handwrittenSymbolicReferences(v, b.(int8), flag)
	case int16:
		return handwrittenSymbolicReferences(v, b.(int16), flag)
	case int32:
		return handwrittenSymbolicReferences(v, b.(int32), flag)
	case int64:
		return handwrittenSymbolicReferences(v, b.(int64), flag)
	case uint8:
		return handwrittenSymbolicReferences(v, b.(uint8), flag)
	case uint16:
		return handwrittenSymbolicReferences(v, b.(uint16), flag)
	case uint32:
		return handwrittenSymbolicReferences(v, b.(uint32), flag)
	case uint64:
		return handwrittenSymbolicReferences(v, b.(uint64), flag)
	case float32:
		return handwrittenSymbolicReferences(v, b.(float32), flag)
	case float64:
		return handwrittenSymbolicReferences(v, b.(float64), flag)
	case bool:
		return handwrittenSymbolicReferences(v, b.(bool), flag)
	case string:
		return handwrittenSymbolicReferences(v, b.(string), flag)
	}
	panic("unexpected symbolic reference type")
}
