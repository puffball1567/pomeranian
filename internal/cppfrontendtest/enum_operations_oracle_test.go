package cppfrontendtest

import (
	"fmt"
	"strings"
)

type enumResourceCounts struct{ live, created, released uint64 }
type enumReferenceHolder struct {
	value  enumU64
	active bool
	counts *enumResourceCounts
}

func referenceEnumHolder(c *enumResourceCounts, value enumU64) *enumReferenceHolder {
	c.live++
	c.created++
	return &enumReferenceHolder{value: value, active: true, counts: c}
}
func (p *enumReferenceHolder) close() {
	if p.active {
		p.active = false
		p.counts.live--
		p.counts.released++
	}
}
func (p *enumReferenceHolder) read() enumU64     { return p.value }
func (p *enumReferenceHolder) set(value enumU64) { p.value = value }
func (p *enumReferenceHolder) exchange(value enumU64) enumU64 {
	old := p.value
	p.value = value
	return old
}

func referenceEnumDispatch[T enumInteger](value, high T) uint64 {
	switch value {
	case T(0):
		return 10
	case T(1):
		return 20
	case high:
		return 30
	default:
		return 40
	}
}
func referenceEnumFlow[T enumInteger](value, high T) uint64 {
	var n uint64
	switch value {
	default:
		n = 100
		fallthrough
	case T(0):
		n += 3
		fallthrough
	case T(1):
		n += 5
	case high:
		n = 9
	}
	return n
}
func referenceEnumWidth[T enumInteger](x, y uint64, high T) []uint64 {
	value := T(x)
	var n uint64
	for _, v := range [4]T{value, 0, 1, high} {
		switch v {
		case T(1):
			continue
		case T(0):
			n += 2
		default:
			n += 3
		}
		n += 5
	}
	echo := func(v T) T { return v }
	return []uint64{uint64(echo(value)), referenceEnumDispatch(value, high), referenceEnumFlow(value, high), n, referenceEnumDispatch(T(y), high)}
}
func referenceEnumValues(c *enumResourceCounts, x, y uint64) []uint64 {
	seed := enumU64(x)
	p := referenceEnumHolder(c, seed)
	defer func() { p.close() }()
	q := referenceEnumHolder(c, enumU64(enumI8(x)))
	defer q.close()
	first := p.read()
	seed = enumU64(y)
	retained := p.read()
	p.set(seed)
	seed = 0
	saved := p.read()
	old := p.exchange(enumU64(x))
	exchanged := p.read()
	byValue := func(_ *enumReferenceHolder, v enumU64) enumU64 { return v }(p, enumU64(y))
	byRef := func(_ *enumReferenceHolder, v enumU64) enumU64 { return v }(p, enumU64(y))
	observed := p.read()
	// Replacement releases the previous unique resource before the final scope
	// cleanup. Explicit model releases do not depend on Go garbage collection.
	p.close()
	p = referenceEnumHolder(c, enumU64(y))
	var selected *enumReferenceHolder
	if x&1 == 0 {
		selected = referenceEnumHolder(c, enumU64(enumI8(y)))
	} else {
		selected = referenceEnumHolder(c, enumU64(y))
	}
	defer selected.close()
	referenceEnumHolder(c, 42).close()
	before := c.live
	var inCase uint64
	switch p.read() {
	case enumU64(1):
		func() {
			temp := referenceEnumHolder(c, enumU64(enumI8(x)))
			defer temp.close()
			inCase = uint64(temp.read())
		}()
	default:
		func() { temp := referenceEnumHolder(c, enumU64(x)); defer temp.close(); inCase = uint64(temp.read()) }()
	}
	values := []uint64{1, 1, uint64(first), uint64(retained), uint64(q.read()), uint64(saved), uint64(old), uint64(exchanged), uint64(byValue), uint64(byRef), uint64(observed), uint64(p.read()), uint64(selected.read()), before, inCase, c.live}
	for _, row := range [][]uint64{
		referenceEnumWidth[enumI8](x, y, 127), referenceEnumWidth[enumI16](x, y, 32767), referenceEnumWidth[enumI32](x, y, 2147483647), referenceEnumWidth[enumI64](x, y, 9223372036854775807),
		referenceEnumWidth[enumU8](x, y, 255), referenceEnumWidth[enumU16](x, y, 65535), referenceEnumWidth[enumU32](x, y, 4294967295), referenceEnumWidth[enumU64](x, y, ^enumU64(0)),
	} {
		values = append(values, row...)
	}
	return values
}
func referenceEnumEffects(n uint8) []uint64 {
	var trace, calls, result uint64
	step := func(v uint8) enumU8 { trace = trace*10 + uint64(v); calls++; return enumU8(v) }
	switch step(n) {
	default:
		result = 99
		fallthrough
	case step(0):
		result += 5
		fallthrough
	case step(1):
		result += 7
	case step(2):
		result += 11
	}
	firstTrace, firstCalls := trace, calls
	switch step(1) {
	}
	return []uint64{result, firstTrace, firstCalls, trace, calls}
}
func enumOperationsVectors() (string, string) {
	var input, want strings.Builder
	for _, row := range taskDataInputs() {
		fmt.Fprintln(&input, row.x, row.y)
		counts := &enumResourceCounts{}
		values := referenceEnumValues(counts, row.x, row.y)
		values = append(values, referenceEnumEffects(uint8(row.x&3))...)
		values = append(values, counts.live, counts.created, counts.released)
		for _, v := range values {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
