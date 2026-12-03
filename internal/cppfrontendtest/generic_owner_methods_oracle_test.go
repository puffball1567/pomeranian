package cppfrontendtest

// Go generic functions receive an explicit pointer receiver. The payload type
// varies independently of this concrete, uniquely owned int64 resource.
type goGenericMethodHost struct {
	owner  *int64
	writes int64
}

func makeGoGenericMethodHost(n int64) *goGenericMethodHost                   { return &goGenericMethodHost{owner: &n} }
func (p *goGenericMethodHost) read() int64                                   { return *p.owner }
func genericMethodObserve[T any](p *goGenericMethodHost, n int64, value T) T { p.read(); return value }
func genericMethodUpdate[T any](p *goGenericMethodHost, n int64, value T) T {
	*p.owner = n
	return value
}
func genericMethodBorrow[T any](p *goGenericMethodHost, v *int64, value T) T { _ = *v; return value }
func genericMethodMutate[T any](p *goGenericMethodHost, v *int64, n int64, value T) T {
	*v = n
	*p.owner = *v
	return value
}
func genericMethodAdopt[T any](p *goGenericMethodHost, v *int64, value T) T {
	p.owner = v
	return value
}
func genericMethodPass[T any](p *goGenericMethodHost, v *int64, value T) *int64 { p.read(); return v }
func genericMethodDefault[T any](p *goGenericMethodHost, value T) T {
	before := p.read()
	*p.owner = before + 1
	return value
}
func genericMethodFirst[T, U any](p *goGenericMethodHost, first T, second U) T {
	p.read()
	return first
}
func handwrittenGenericMethodOwners[T any](seed uint64, left, right T) ([]collectionValue, []int64) {
	n := int64(seed % 1000)
	p := makeGoGenericMethodHost(n)
	a := genericMethodUpdate(p, p.read()+1, left)
	first := p.read()
	b := genericMethodObserve(p, p.read(), right)
	v := p.read()
	c := genericMethodBorrow(p, &v, left)
	v2 := p.read()
	d := genericMethodMutate(p, &v2, p.read()+1, right)
	second := p.read()
	v3 := p.read() + 1
	e := genericMethodAdopt(p, &v3, left)
	third := p.read()
	v4 := p.read()
	held := genericMethodPass(p, &v4, right)
	f := genericMethodDefault(p, right)
	fourth := p.read()
	g := genericMethodUpdate(makeGoGenericMethodHost(n), n+1, left)
	h := genericMethodUpdate(p, p.read()+1, right)
	var selected *goGenericMethodHost
	var picked T
	if seed%2 == 0 {
		selected = makeGoGenericMethodHost(n)
		picked = left
	} else {
		selected = makeGoGenericMethodHost(n + 1)
		picked = right
	}
	i := genericMethodObserve(selected, p.read(), picked)
	j := genericMethodFirst(p, right, p.read())
	out := make([]collectionValue, 0, 10)
	for _, v := range []T{a, b, c, d, e, f, g, h, i, j} {
		out = append(out, collectionToken(v))
	}
	return out, []int64{n, first, second, third, *held, fourth, p.read()}
}
func handwrittenGenericMethodProfile(f collectionFixture, seed uint64) ([]collectionValue, []int64) {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenGenericMethodOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenGenericMethodOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenGenericMethodOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenGenericMethodOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenGenericMethodOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenGenericMethodOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenGenericMethodOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenGenericMethodOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenGenericMethodOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenGenericMethodOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenGenericMethodOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenGenericMethodOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}

func handwrittenGenericMethodExercise(seed int64) []int64 {
	p := makeGoGenericMethodHost(seed)
	add := func(receiver *goGenericMethodHost, n int64, value int64) int64 {
		*receiver.owner += n
		receiver.writes++
		return receiver.read()
	}
	for i := 0; i < 64; i++ {
		add(p, 1, p.read())
		add(p, 1, p.read())
		add(p, -1, p.read())
	}
	before := p.read()
	replacement := p.read() + 3
	p.owner = &replacement
	p.writes++
	fresh := makeGoGenericMethodHost(seed)
	last := add(fresh, 42, p.read())
	return []int64{before, p.read(), p.writes, last}
}
