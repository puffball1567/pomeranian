package cppfrontendtest

import (
	"fmt"
	"strings"
)

type handwrittenCopyPacket[T comparable] struct {
	items []T
	run   func(T) T
	value T
}

func handwrittenCopyPacketValue[T comparable](p handwrittenCopyPacket[T]) handwrittenCopyPacket[T] {
	return handwrittenCopyPacket[T]{append([]T{}, p.items...), p.run, p.value}
}
func handwrittenCopyPacketReference[T comparable](p handwrittenCopyPacket[T]) handwrittenCopyPacket[T] {
	reference := handwrittenCopyPacketValue[T]
	return reference(p)
}
func handwrittenCopyPacketProject[T comparable](p handwrittenCopyPacket[T]) T {
	callback := p.run
	if callback == nil {
		callback = handwrittenReferenceIdentity[T]
	}
	return callback(p.value)
}
func handwrittenCopyRecords[T comparable](a, b, z T, n uint32, flag bool) string {
	var callback func(T) T = handwrittenReferenceIdentity[T]
	if flag {
		callback = func(T) T { return z }
	}
	packet := handwrittenCopyPacket[T]{[]T{a, b}, callback, a}
	copied := handwrittenCopyPacketValue(packet)
	any := handwrittenCopyPacketValue(packet)
	reference := handwrittenCopyPacketReference(packet)
	contextual := handwrittenCopyPacketReference(packet)
	changed := handwrittenCopyPacketValue(reference)
	changed.items[0] = b
	changed.value = b
	changed.run = handwrittenReferenceIdentity[T]
	nestedOuter := handwrittenCopyPacketValue(packet)
	nestedPair := [2]handwrittenCopyPacket[T]{handwrittenCopyPacketValue(packet), handwrittenCopyPacketValue(packet)}
	fixed := [2]handwrittenCopyPacket[T]{handwrittenCopyPacketValue(packet), handwrittenCopyPacketValue(packet)}
	defaulted := handwrittenCopyPacketValue(packet)
	defaults := append([]handwrittenCopyPacket[T]{}, handwrittenCopyPacketValue(packet))
	loop := handwrittenCopyPacketValue(packet)
	for i := uint32(0); i < n; i++ {
		loop = handwrittenCopyPacketReference(loop)
	}
	folded := handwrittenCopyPacketValue(packet)
	for _, v := range []T{b, a} {
		next := handwrittenCopyPacketValue(folded)
		next.items = append(next.items, v)
		next.value = v
		folded = next
	}
	empty := handwrittenCopyPacket[T]{items: []T{}, value: a}
	packets := []handwrittenCopyPacket[T]{packet, copied, any, reference, contextual, changed, nestedOuter, nestedPair[1], fixed[1], defaulted, defaults[0], handwrittenCopyPacketValue(loop), folded, empty}
	var out strings.Builder
	for _, p := range packets {
		writeGenericCollectionValues(&out, p.items)
		fmt.Fprint(&out, collectionToken(p.value).token, " ")
	}
	for _, p := range packets {
		fmt.Fprint(&out, collectionToken(handwrittenCopyPacketProject(p)).token, " ")
	}
	for _, p := range packets {
		fmt.Fprint(&out, collectionToken(p.run != nil).token, " ")
	}
	return out.String()
}
func copyRecordExpected(f collectionFixture, x, y uint64, n uint32, flag bool) string {
	a, b, z := f.values(x)[0].value, f.values(y)[0].value, f.values(x)[1].value
	switch v := a.(type) {
	case int8:
		return handwrittenCopyRecords(v, b.(int8), z.(int8), n, flag)
	case int16:
		return handwrittenCopyRecords(v, b.(int16), z.(int16), n, flag)
	case int32:
		return handwrittenCopyRecords(v, b.(int32), z.(int32), n, flag)
	case int64:
		return handwrittenCopyRecords(v, b.(int64), z.(int64), n, flag)
	case uint8:
		return handwrittenCopyRecords(v, b.(uint8), z.(uint8), n, flag)
	case uint16:
		return handwrittenCopyRecords(v, b.(uint16), z.(uint16), n, flag)
	case uint32:
		return handwrittenCopyRecords(v, b.(uint32), z.(uint32), n, flag)
	case uint64:
		return handwrittenCopyRecords(v, b.(uint64), z.(uint64), n, flag)
	case float32:
		return handwrittenCopyRecords(v, b.(float32), z.(float32), n, flag)
	case float64:
		return handwrittenCopyRecords(v, b.(float64), z.(float64), n, flag)
	case bool:
		return handwrittenCopyRecords(v, b.(bool), z.(bool), n, flag)
	case string:
		return handwrittenCopyRecords(v, b.(string), z.(string), n, flag)
	}
	panic("unsupported copy-record type")
}
