package cppfrontendtest

// The handwritten reference retains a complete resource per call, selects its
// Box slot, and transfers only the selected Box for an adopting method.
func goTemporaryResource[T any](a, b T) *goFieldResource[T] {
	return &goFieldResource[T]{owner: makeGoFieldBox(a), second: makeGoFieldBox(b)}
}
func goTemporaryAdopt[T any](p *goFieldCell[T], r *goFieldResource[T], before T) T {
	p.owner = r.owner
	r.owner = goFieldBox[T]{}
	return before
}
func handwrittenTemporaryFieldOwners[T any](seed uint64, left, right T) []collectionValue {
	p := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	r := goTemporaryResource(right, left)
	borrowed := p.borrow(&r.owner, p.read())
	r = goTemporaryResource(right, left)
	before := p.mutate(&r.owner, right, p.read())
	changed := [2]T{*r.owner.value, before}
	afterChange := p.read()
	r = goTemporaryResource(left, right)
	adopted := goTemporaryAdopt(p, r, p.read())
	afterAdopt := p.read()
	r = goTemporaryResource(right, left)
	copied := p.copy(&r.owner)
	afterCopy := p.read()
	r = goTemporaryResource(left, right)
	generic := p.generic(&r.owner, p.read(), left)
	r = goTemporaryResource(left, right)
	cloned := p.clone(&r.owner, p.read())
	freshCell := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	r = goTemporaryResource(right, left)
	fresh := freshCell.borrow(&r.owner, left)
	if seed%2 == 0 {
		r = goTemporaryResource(left, right)
	} else {
		r = goTemporaryResource(right, left)
	}
	selected := goTemporaryAdopt(p, r, p.read())
	afterSelect := p.read()
	array := []goFieldBox[T]{makeGoFieldBox(left)}
	arrayRead := *array[0].value
	array = []goFieldBox[T]{makeGoFieldBox(right)}
	*array[0].value = left
	arrayMut := *array[0].value
	array = []goFieldBox[T]{makeGoFieldBox(right)}
	kept := array
	array = nil
	values := []T{borrowed[0], borrowed[1], changed[0], changed[1], afterChange, adopted, afterAdopt, copied, afterCopy, generic, *cloned.value, fresh[0], fresh[1], selected, afterSelect, arrayRead, arrayMut, *kept[0].value}
	result := make([]collectionValue, len(values))
	for i, v := range values {
		result[i] = collectionToken(v)
	}
	return result
}
func handwrittenTemporaryFieldProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenTemporaryFieldOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenTemporaryFieldOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenTemporaryFieldOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenTemporaryFieldOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenTemporaryFieldOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenTemporaryFieldOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenTemporaryFieldOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenTemporaryFieldOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenTemporaryFieldOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenTemporaryFieldOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenTemporaryFieldOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenTemporaryFieldOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled temporary field payload type")
	}
}

func handwrittenTemporaryFieldExercise(seed int64) []int64 {
	p := &goFieldCell[int64]{owner: makeGoFieldBox(seed)}
	update := func(n int64) {
		r := goTemporaryResource[int64](0, 99)
		*r.owner.value = n
		*p.owner.value = *r.owner.value
		p.writes++
	}
	for i := 0; i < 64; i++ {
		update(p.read() + 1)
		update(p.read() + 1)
		update(p.read() - 1)
	}
	before := p.read()
	r := goTemporaryResource[int64](0, 99)
	next := p.read() + 3
	goTemporaryAdopt(p, r, next)
	*p.owner.value = next
	p.writes++
	return []int64{before, p.read(), p.writes, p.read()}
}
