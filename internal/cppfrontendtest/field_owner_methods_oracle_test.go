package cppfrontendtest

// A field borrow refers to the Box wrapper slot, not a captured payload pointer.
// Replacing a slot changes its uniquely held payload while preserving that slot.
type goFieldBox[T any] struct{ value *T }
type goFieldResource[T any] struct{ owner, second goFieldBox[T] }
type goFieldCell[T any] struct {
	owner  goFieldBox[T]
	writes int64
}

func makeGoFieldBox[T any](v T) goFieldBox[T]                    { return goFieldBox[T]{value: &v} }
func (p *goFieldCell[T]) read() T                                { return *p.owner.value }
func (p *goFieldCell[T]) borrow(v *goFieldBox[T], before T) [2]T { return [2]T{*v.value, before} }
func (p *goFieldCell[T]) mutate(v *goFieldBox[T], n T, before T) T {
	*v.value = n
	*p.owner.value = *v.value
	return before
}
func (p *goFieldCell[T]) copy(v *goFieldBox[T]) T {
	before := p.read()
	*p.owner.value = *v.value
	return before
}
func (p *goFieldCell[T]) pair(a, b *goFieldBox[T]) [2]T        { return [2]T{*a.value, *b.value} }
func (p *goFieldCell[T]) generic(v *goFieldBox[T], tag, n T) T { *v.value = n; return tag }
func (p *goFieldCell[T]) clone(v *goFieldBox[T], before T) goFieldBox[T] {
	return makeGoFieldBox(*v.value)
}
func (p *goFieldCell[T]) same(v *goFieldBox[T]) [2]T { return [2]T{p.read(), *v.value} }
func replaceGoField[T any](source *goFieldResource[T], n T) T {
	before := *source.owner.value
	source.owner = makeGoFieldBox(n)
	return before
}
func handwrittenFieldOwners[T any](seed uint64, left, right T) []collectionValue {
	p := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	source := &goFieldResource[T]{owner: makeGoFieldBox(right), second: makeGoFieldBox(right)}
	borrowed := p.borrow(&source.owner, p.read())
	observed := *source.owner.value
	before := p.mutate(&source.owner, left, p.read())
	mutated := *source.owner.value
	afterMutate := p.read()
	defaulted := p.copy(&source.second)
	afterCopy := p.read()
	pair := p.pair(&source.owner, &source.second)
	generic := p.generic(&source.second, p.read(), left)
	afterGeneric := *source.second.value
	cloned := p.clone(&source.owner, p.read())
	same := p.same(&p.owner)
	slot := &source.owner
	argument := replaceGoField(source, right)
	replacing := p.mutate(slot, left, argument)
	values := []T{borrowed[0], borrowed[1], observed, before, mutated, afterMutate, defaulted, afterCopy, pair[0], pair[1], generic, afterGeneric, *cloned.value, same[0], same[1], replacing, *source.owner.value, p.read()}
	result := make([]collectionValue, len(values))
	for i, v := range values {
		result[i] = collectionToken(v)
	}
	return result
}
func handwrittenFieldProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenFieldOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenFieldOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenFieldOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenFieldOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenFieldOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenFieldOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenFieldOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenFieldOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenFieldOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenFieldOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenFieldOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenFieldOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}

func handwrittenFieldExercise(seed int64) []int64 {
	p := &goFieldCell[int64]{owner: makeGoFieldBox(seed)}
	source := &goFieldResource[int64]{owner: makeGoFieldBox(seed + 1)}
	update := func(slot *goFieldBox[int64], n int64) { *slot.value = n; *p.owner.value = *slot.value; p.writes++ }
	for i := 0; i < 64; i++ {
		update(&source.owner, p.read()+1)
		update(&source.owner, p.read()+1)
		update(&source.owner, p.read()-1)
	}
	before := p.read()
	slot := &source.owner
	argument := replaceGoField(source, p.read()+3) + 3
	update(slot, argument)
	return []int64{before, p.read(), p.writes, *source.owner.value}
}
