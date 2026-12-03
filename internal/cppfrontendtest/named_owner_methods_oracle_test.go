package cppfrontendtest

// Each named pointer is a separately held payload. Borrows keep that pointer;
// adoption and returned ownership transfer its use without cloning the value.
type goNamedCell[T any] struct {
	owner  *T
	writes int64
}

func makeGoNamedCell[T any](v T) *goNamedCell[T]       { return &goNamedCell[T]{owner: &v} }
func (p *goNamedCell[T]) read() T                      { return *p.owner }
func (p *goNamedCell[T]) replace(v *T)                 { p.owner = v }
func (p *goNamedCell[T]) borrow(v *T, before T) [2]T   { return [2]T{*v, before} }
func (p *goNamedCell[T]) mutate(v *T, n T, before T) T { *v = n; *p.owner = *v; return before }
func (p *goNamedCell[T]) pass(v *T, before T) *T       { return v }
func (p *goNamedCell[T]) defaults(v *T) T              { before := p.read(); *p.owner = *v; return before }
func (p *goNamedCell[T]) pair(a, b *T) [2]T            { return [2]T{*a, *b} }
func (p *goNamedCell[T]) touch(other *goNamedCell[T], before T) T {
	*p.owner = other.read()
	return before
}
func (p *goNamedCell[T]) generic(v *T, tag, n T) T        { *v = n; return tag }
func (p *goNamedCell[T]) same(other *goNamedCell[T]) [2]T { return [2]T{p.read(), other.read()} }
func handwrittenNamedOwners[T any](seed uint64, left, right T) []collectionValue {
	p := makeGoNamedCell(left)
	a := goFreshBox(right)
	borrowed := p.borrow(a, p.read())
	observed := *a
	before := p.mutate(a, left, p.read())
	mutated := *a
	p.replace(a)
	replaced := p.read()
	b := goFreshBox(right)
	defaulted := p.defaults(b)
	afterDefault := *b
	passed := goFreshBox(left)
	held := p.pass(passed, p.read())
	pair := p.pair(b, b)
	other := makeGoNamedCell(left)
	beforeOther := p.touch(other, p.read())
	afterOther := p.read()
	generic := p.generic(b, p.read(), left)
	same := p.same(p)
	values := []T{borrowed[0], borrowed[1], observed, before, mutated, replaced, defaulted, afterDefault, *held, pair[0], pair[1], beforeOther, afterOther, other.read(), generic, *b, same[0], same[1]}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenNamedProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenNamedOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenNamedOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenNamedOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenNamedOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenNamedOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenNamedOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenNamedOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenNamedOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenNamedOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenNamedOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenNamedOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenNamedOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}

func handwrittenNamedExercise(seed int64) []int64 {
	p := makeGoNamedCell(seed)
	value := goFreshBox(seed + 1)
	update := func(n int64) { *value = n; *p.owner = *value; p.writes++ }
	for i := 0; i < 64; i++ {
		update(p.read() + 1)
		update(p.read() + 1)
		update(p.read() - 1)
	}
	before := p.read()
	next := p.read() + 3
	*value = next
	p.owner = value
	p.writes++
	return []int64{before, p.read(), p.writes, *p.owner}
}
