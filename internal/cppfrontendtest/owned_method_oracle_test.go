package cppfrontendtest

// This Go program uses pointer receivers for mutation and explicit pointer
// replacement. It is independent of the KIR representation and C++ emitter.
type goOwnedMethod[T any] struct {
	value  *T
	writes int64
}

func (p *goOwnedMethod[T]) read() T     { return *p.value }
func (p *goOwnedMethod[T]) put(v T)     { *p.value = v; p.writes++ }
func (p *goOwnedMethod[T]) reset(v T)   { p.value = &v; p.writes++ }
func storeOwnedMethod[T any](p *T, v T) { *p = v }
func (p *goOwnedMethod[T]) forward(v T) { storeOwnedMethod(p.value, v); p.writes++ }
func (p *goOwnedMethod[T]) fresh() *T   { v := p.read(); return &v }
func handwrittenOwnedMethods[T any](left, right T) []collectionValue {
	initial := left
	p := &goOwnedMethod[T]{value: &initial}
	before := p.read()
	p.put(right)
	first := p.read()
	p.reset(left)
	second := p.read()
	p.forward(right)
	third := p.read()
	next := p
	p = nil
	next.put(left)
	fourth := next.read()
	fresh := next.fresh()
	other := &goOwnedMethod[T]{value: &right}
	values := []T{before, first, second, third, fourth, *fresh, other.read(), next.read()}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenOwnedMethodProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenOwnedMethods(left.(int8), right.(int8))
	case "int16":
		return handwrittenOwnedMethods(left.(int16), right.(int16))
	case "int32":
		return handwrittenOwnedMethods(left.(int32), right.(int32))
	case "int64":
		return handwrittenOwnedMethods(left.(int64), right.(int64))
	case "uint8":
		return handwrittenOwnedMethods(left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenOwnedMethods(left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenOwnedMethods(left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenOwnedMethods(left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenOwnedMethods(left.(bool), right.(bool))
	case "float32":
		return handwrittenOwnedMethods(left.(float32), right.(float32))
	case "float64":
		return handwrittenOwnedMethods(left.(float64), right.(float64))
	case "string":
		return handwrittenOwnedMethods(left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}

func handwrittenOwnedMethodExercise(seed int64) []int64 {
	value := seed
	p := &goOwnedMethod[int64]{value: &value}
	add := func(n int64) { p.put(p.read() + n) }
	forward := func(n int64) { add(n) }
	for i := 0; i < 64; i++ {
		add(1)
		forward(1)
		add(-1)
	}
	before := p.read()
	forward(3)
	return []int64{before, p.read(), p.writes, *p.value}
}
