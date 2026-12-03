package cppfrontendtest

// Go models omitted arguments with explicit wrapper methods. Every explicit
// argument is observed before the wrapper computes defaults in declaration order.
type goDefaultCell[T any] struct {
	value    *T
	fallback T
}

func (p *goDefaultCell[T]) read() T            { return *p.value }
func (p *goDefaultCell[T]) put(v T)            { *p.value = v }
func (p *goDefaultCell[T]) flip(v T) T         { *p.value = v; return *p.value }
func (p *goDefaultCell[T]) putDefault()        { v := p.read(); p.put(v) }
func (p *goDefaultCell[T]) mix(a, b, c T) [3]T { *p.value = c; return [3]T{a, b, c} }
func (p *goDefaultCell[T]) mixDefault(a T) [3]T {
	b := p.flip(p.fallback)
	c := a
	return p.mix(a, b, c)
}
func (p *goDefaultCell[T]) mixThird(a, b T) [3]T { c := a; return p.mix(a, b, c) }
func (p *goDefaultCell[T]) freshDefault() *T     { v := p.read(); return &v }
func (p *goDefaultCell[T]) peekDefault() T       { v := p.read(); return v }
func handwrittenDefaults[T any](left, right T) []collectionValue {
	initial := left
	p := &goDefaultCell[T]{&initial, left}
	p.putDefault()
	a := p.read()
	v := p.flip(right)
	p.put(v)
	b := p.read()
	explicit := p.read()
	first := p.mixDefault(explicit)
	after := p.read()
	one := p.read()
	two := p.flip(left)
	second := p.mixThird(one, two)
	fresh := p.freshDefault()
	other := left
	q := &goDefaultCell[T]{&other, right}
	values := []T{a, b, first[0], first[1], first[2], after, second[0], second[1], second[2], *fresh, q.peekDefault(), p.read()}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenDefaultProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenDefaults(left.(int8), right.(int8))
	case "int16":
		return handwrittenDefaults(left.(int16), right.(int16))
	case "int32":
		return handwrittenDefaults(left.(int32), right.(int32))
	case "int64":
		return handwrittenDefaults(left.(int64), right.(int64))
	case "uint8":
		return handwrittenDefaults(left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenDefaults(left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenDefaults(left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenDefaults(left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenDefaults(left.(bool), right.(bool))
	case "float32":
		return handwrittenDefaults(left.(float32), right.(float32))
	case "float64":
		return handwrittenDefaults(left.(float64), right.(float64))
	case "string":
		return handwrittenDefaults(left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}
