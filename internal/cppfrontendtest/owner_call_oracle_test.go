package cppfrontendtest

// The Go oracle writes each value observation explicitly before later effects,
// matching the source language's complete left-to-right argument snapshots.
type goSnapshotCell[T any] struct{ value *T }

func (p *goSnapshotCell[T]) read() T          { return *p.value }
func (p *goSnapshotCell[T]) put(v T)          { *p.value = v }
func (p *goSnapshotCell[T]) flip(v T) T       { *p.value = v; return *p.value }
func (p *goSnapshotCell[T]) pair(a, b T) [2]T { *p.value = b; return [2]T{a, b} }
func handwrittenSnapshots[T any](seed uint64, left, right T) []collectionValue {
	initial := left
	p := &goSnapshotCell[T]{&initial}
	value := p.read()
	p.put(value)
	a := p.read()
	if seed%2 == 0 {
		value = p.flip(right)
	} else {
		value = p.read()
	}
	p.put(value)
	b := p.read()
	first := p.read()
	second := p.flip(left)
	pair := p.pair(first, second)
	c := p.read()
	value = p.flip(right)
	p.put(value)
	d := p.read()
	values := []T{a, b, pair[0], pair[1], c, d, left, right}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenSnapshotProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenSnapshots(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenSnapshots(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenSnapshots(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenSnapshots(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenSnapshots(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenSnapshots(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenSnapshots(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenSnapshots(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenSnapshots(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenSnapshots(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenSnapshots(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenSnapshots(seed, left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}
