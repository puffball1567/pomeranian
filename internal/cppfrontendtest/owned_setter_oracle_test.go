package cppfrontendtest

// The Go reference uses a uniquely held pointer and explicit receiver transfer.
// Snapshot results are ordinary typed values, independent of the live owner.
type goOwnedSetter[T any] struct {
	value  *T
	writes int64
}

func (p *goOwnedSetter[T]) read() T   { return *p.value }
func (p *goOwnedSetter[T]) set(v T)   { *p.value = v; p.writes++ }
func (p *goOwnedSetter[T]) reset(v T) { p.set(v) }
func handwrittenOwnedSetter[T any](left, right T) []collectionValue {
	initial := left
	p := &goOwnedSetter[T]{value: &initial}
	before := p.read()
	p.set(right)
	first := p.read()
	p.set(left)
	second := p.read()
	next := p
	p = nil
	next.reset(right)
	values := []T{before, first, second, next.read(), before, next.read()}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenOwnedProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenOwnedSetter(left.(int8), right.(int8))
	case "int16":
		return handwrittenOwnedSetter(left.(int16), right.(int16))
	case "int32":
		return handwrittenOwnedSetter(left.(int32), right.(int32))
	case "int64":
		return handwrittenOwnedSetter(left.(int64), right.(int64))
	case "uint8":
		return handwrittenOwnedSetter(left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenOwnedSetter(left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenOwnedSetter(left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenOwnedSetter(left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenOwnedSetter(left.(bool), right.(bool))
	case "float32":
		return handwrittenOwnedSetter(left.(float32), right.(float32))
	case "float64":
		return handwrittenOwnedSetter(left.(float64), right.(float64))
	case "string":
		return handwrittenOwnedSetter(left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}
func handwrittenOwnedExercise(seed int64) []int64 {
	value := seed
	p := &goOwnedSetter[int64]{value: &value}
	for i := 0; i < 64; i++ {
		p.set(p.read() + 1)
		p.set(p.read() + 1)
		p.set(p.read() - 1)
	}
	before := p.read()
	p.set(p.read() + 3)
	return []int64{before, p.read(), p.writes, *p.value}
}
