package cppfrontendtest

import (
	"strconv"
	"strings"
)

func genericOwnerReferenceRead[T any](owner *int64, value T) T { _ = *owner; return value }
func genericOwnerReferenceUpdate[T any](owner *int64, delta int64, value T) T {
	*owner += delta
	return value
}
func genericOwnerReferencePair[T, U any](owner *int64, first T, _ U) T { _ = *owner; return first }
func genericOwnerReferenceReplace[T any](owner *int64, items []T, value T) []T {
	_ = *owner
	result := append([]T(nil), items...)
	result[0] = value
	return result
}

func handwrittenGenericOwners(seed int64) string {
	n := seed % 1000
	p, r, native := n, n+10, n+30
	var events []int64
	step := func(tag, value int64) int64 { events = append(events, tag); return value }
	a := genericOwnerReferenceRead(&p, step(1, n+1))
	delta := step(2, 5)
	b := genericOwnerReferenceUpdate(&p, delta, step(3, n+2))
	c := genericOwnerReferenceRead(&p, step(4, n)%2 == 0)
	d := genericOwnerReferenceRead(&p, step(5, n+3))
	e := genericOwnerReferenceRead(&r, step(6, n+4))
	delta = step(7, 2)
	f := genericOwnerReferenceUpdate(&r, delta, step(8, n+5))
	delta = step(9, 3)
	g := genericOwnerReferenceUpdate(&r, delta, step(10, n+6))
	text := genericOwnerReferenceRead(&p, "generic\x00"+strconv.FormatInt(step(11, n+7), 10))
	left, right := step(12, n+8), step(13, n+9)
	fixed := genericOwnerReferenceRead(&p, [2]int64{left, right})
	original := []int64{n + 10, n + 11}
	changed := genericOwnerReferenceReplace(&p, original, step(14, n+12))
	defaulted := genericOwnerReferenceRead(&p, step(15, n+13))
	record := struct {
		code   int64
		values [2]int64
		text   string
	}{n + 14, [2]int64{n + 15, n + 16}, "record\x00" + strconv.FormatInt(n, 10)}
	step(16, 0)
	recordCopy := genericOwnerReferenceRead(&p, record)
	recordCopy.values[0] = n + 17
	originalMap := map[string]int64{"key": n + 18}
	changedMap := map[string]int64{}
	for k, v := range originalMap {
		changedMap[k] = v
	}
	changedMap["key"] = step(17, n+19)
	callback := genericOwnerReferencePair(&p, func(v int64) int64 { return v + 1 }, step(18, n+20))
	callbackValue := callback(n)
	fp32 := genericOwnerReferenceRead(&p, float32(step(19, n+21)))
	fp64 := genericOwnerReferenceRead(&p, float64(step(20, n+22)))
	z64 := genericOwnerReferenceRead(&p, complex(float32(step(21, n+23)), float32(n+24)))
	z128 := genericOwnerReferenceRead(&p, complex(float64(step(22, n+25)), float64(n+26)))
	delta = step(23, 7)
	nativeUpdated := genericOwnerReferenceUpdate(&native, delta, step(24, n+27))
	nativeNow := native
	nativeDropped := step(25, n+28)
	direct, staged := n+40, n+40
	step(26, 3)
	kept := n + 100
	step(27, n+29)
	lazy := int64(0)
	if c {
		lazy = genericOwnerReferenceRead(&p, step(30, n+32))
	} else {
		lazy = genericOwnerReferenceRead(&p, step(31, n+33))
	}
	localOwner := n
	localValue := genericOwnerReferenceRead(&localOwner, step(32, n+34))
	pValue := p
	dropped := step(28, n+30)
	step(29, n+31)
	flag := int64(0)
	if c {
		flag = 1
	}
	values := []int64{a, b, flag, d, e, f, g, pValue, r, n + 20, fixed[0], fixed[1], original[0], changed[0], defaulted, record.values[0], recordCopy.values[0], originalMap["key"], changedMap["key"], callbackValue, int64(fp32), int64(fp64), int64(real(z64)), int64(imag(z64)), int64(real(z128)), int64(imag(z128)), nativeNow, nativeUpdated, nativeDropped, direct, staged, 2, 2, kept, dropped, lazy, localValue, int64(len(events))}
	numbers := make([]string, len(values))
	for i, value := range values {
		numbers[i] = strconv.FormatInt(value, 10)
	}
	var trace strings.Builder
	for _, tag := range events {
		trace.WriteString(strconv.FormatInt(tag, 10))
		trace.WriteByte(',')
	}
	return strings.Join(numbers, "|") + "|" + text + "|" + recordCopy.text + "|" + trace.String() + "|generic\x00"
}
