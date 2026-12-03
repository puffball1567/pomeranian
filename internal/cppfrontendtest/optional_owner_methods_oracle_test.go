package cppfrontendtest

// Known method identities are non-null, so the handwritten Go reference always
// invokes them and explicitly discards their results. Box adoption clears its
// transferred slot; bound aliases retain one receiver state.
type goOptionalCell[T any] struct {
	owner  goFieldBox[T]
	writes int64
}

func newGoOptionalCell[T any](v T) *goOptionalCell[T] {
	return &goOptionalCell[T]{owner: makeGoFieldBox(v)}
}
func (p *goOptionalCell[T]) read() T { return *p.owner.value }
func (p *goOptionalCell[T]) before(v T) T {
	old := p.read()
	*p.owner.value = v
	p.writes++
	return old
}
func (p *goOptionalCell[T]) defaults(values ...T) T {
	v := p.read()
	if len(values) > 0 {
		v = values[0]
	}
	return p.before(v)
}
func (p *goOptionalCell[T]) generic(v, tag T) T { *p.owner.value = v; p.writes++; return tag }
func (p *goOptionalCell[T]) rest(values ...T) T {
	if len(values) > 0 {
		*p.owner.value = values[len(values)-1]
	}
	p.writes++
	return p.read()
}
func (p *goOptionalCell[T]) observe(out *goFieldBox[T], n T) T { *out.value = n; return p.read() }
func (p *goOptionalCell[T]) adopt(v *goFieldBox[T], n T) T {
	p.owner = *v
	*v = goFieldBox[T]{}
	p.writes++
	return n
}
func (p *goOptionalCell[T]) produce(n T) goFieldBox[T] {
	*p.owner.value = n
	p.writes++
	return makeGoFieldBox(n)
}
func handwrittenOptionalOwners[T any](seed uint64, left, right T) []collectionValue {
	p := newGoOptionalCell(left)
	_ = p.before(right)
	a := p.read()
	_ = p.defaults()
	b := p.read()
	_ = p.generic(left, right)
	c := p.read()
	_ = p.rest(right, left)
	d := p.read()
	_ = p.rest([]T{right}...)
	e := p.read()
	_ = p.rest()
	f := p.read()
	out := makeGoFieldBox(left)
	_ = p.observe(&out, right)
	g := *out.value
	h := p.read()
	incoming := makeGoFieldBox(left)
	_ = p.adopt(&incoming, p.read())
	i := p.read()
	_ = p.produce(right)
	j := p.read()
	owner := newGoOptionalCell(right)
	before := owner.before
	alias := before
	_ = alias(left)
	k := before(right)
	_ = before(left)
	l := alias(right)
	m := alias(left)
	defaultOwner := newGoOptionalCell(left)
	defaults := defaultOwner.defaults
	_ = defaults(right)
	n := defaults()
	_ = defaults()
	o := defaults(left)
	genericOwner := newGoOptionalCell(left)
	generic := genericOwner.generic
	_ = generic(right, left)
	z := generic(left, right)
	restOwner := newGoOptionalCell(left)
	rest := restOwner.rest
	_ = rest(right)
	r0 := rest()
	_ = rest(left, right, left)
	r1 := rest()
	_ = rest()
	r2 := rest()
	items := []goFieldBox[T]{makeGoFieldBox(left)}
	*items[0].value = right
	y := *items[0].value
	fresh := newGoOptionalCell(right)
	_ = fresh.observe(&out, left)
	q := *out.value
	values := []T{a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, z, r0, r1, r2, y, q}
	result := make([]collectionValue, len(values))
	for n, v := range values {
		result[n] = collectionToken(v)
	}
	return result
}
func handwrittenOptionalOwnerProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenOptionalOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenOptionalOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenOptionalOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenOptionalOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenOptionalOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenOptionalOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenOptionalOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenOptionalOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenOptionalOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenOptionalOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenOptionalOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenOptionalOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled optional owner payload type")
	}
}

func handwrittenOptionalOwnerExercise(seed int64) []int64 {
	owner := &goFieldCell[int64]{owner: makeGoFieldBox(seed)}
	output := makeGoFieldBox(seed)
	produce := func(n int64, out *goFieldBox[int64]) goFieldBox[int64] {
		*owner.owner.value = n
		*out.value = n
		owner.writes++
		return makeGoFieldBox(owner.writes)
	}
	alias := produce
	for i := 0; i < 64; i++ {
		_ = produce(*output.value+1, &output)
		_ = alias(*output.value+1, &output)
		_ = produce(*output.value-1, &output)
	}
	before := *output.value
	last := alias(*output.value+3, &output)
	return []int64{before, *output.value, *last.value, *output.value}
}
