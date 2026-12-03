package cppfrontendtest

// Pointer-held payloads model independently created receivers. The handwritten
// Go sequence explicitly evaluates a receiver before later source mutations.
type goTemporaryCell[T any] struct{ value *T }

func makeGoTemporary[T any](v T) *goTemporaryCell[T] { return &goTemporaryCell[T]{value: &v} }
func (p *goTemporaryCell[T]) read() T                { return *p.value }
func (p *goTemporaryCell[T]) change(v T) T           { *p.value = v; return p.read() }
func (p *goTemporaryCell[T]) swap(v T) [2]T {
	before := p.read()
	p.change(v)
	return [2]T{before, p.read()}
}
func (p *goTemporaryCell[T]) borrow(v *T) T      { return *v }
func (p *goTemporaryCell[T]) mutate(v *T, n T) T { *v = n; return *v }
func (p *goTemporaryCell[T]) pass(v *T) *T       { return v }
func handwrittenTemporaryOwners[T any](seed uint64, left, right T) []collectionValue {
	a := makeGoTemporary(left).read()
	b := makeGoTemporary(left).change(right)
	pair := makeGoTemporary(left).swap(right)
	v := right
	borrowed := makeGoTemporary(left).borrow(&v)
	v2 := left
	mutated := makeGoTemporary(left).mutate(&v2, right)
	v3 := left
	passed := makeGoTemporary(right).pass(&v3)
	nested := makeGoTemporary(right).read()
	var selected *goTemporaryCell[T]
	if seed%2 == 0 {
		selected = makeGoTemporary(left)
	} else {
		selected = makeGoTemporary(right)
	}
	picked := selected.read()
	source := makeGoTemporary(left)
	receiver := makeGoTemporary(source.read())
	argument := source.change(right)
	ordered := receiver.change(argument)
	values := []T{a, b, pair[0], pair[1], borrowed, mutated, *passed, nested, picked, ordered, source.read()}
	result := make([]collectionValue, len(values))
	for i, v := range values {
		result[i] = collectionToken(v)
	}
	return result
}
func handwrittenTemporaryProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenTemporaryOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenTemporaryOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenTemporaryOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenTemporaryOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenTemporaryOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenTemporaryOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenTemporaryOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenTemporaryOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenTemporaryOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenTemporaryOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenTemporaryOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenTemporaryOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}

func handwrittenTemporaryExercise(seed int64) []int64 {
	sum := int64(0)
	for i := int64(0); i < 64; i++ {
		sum += makeGoTemporary(seed + i).change(seed + i + 1)
		sum += makeGoTemporary(seed - i).read()
		before := makeGoTemporary(seed).swap(i)
		sum += before[0] + before[1]
	}
	last := makeGoTemporary(seed).swap(3)
	return []int64{sum, makeGoTemporary(seed).read(), makeGoTemporary(seed).change(seed + 42), last[0] + last[1]}
}
