package cppfrontendtest

// Each Go helper creates a uniquely held payload. Pointer receivers model the
// checked class borrow, while independent argument pointers model local owners.
type goFreshCell[T any] struct {
	value  *T
	writes int64
}

func goFreshBox[T any](v T) *T               { return &v }
func (p *goFreshCell[T]) read() T            { return *p.value }
func (p *goFreshCell[T]) replace(v *T)       { p.value = v; p.writes++ }
func (p *goFreshCell[T]) borrow(v *T) T      { return *v }
func (p *goFreshCell[T]) mutate(v *T, n T) T { *v = n; return *v }
func (p *goFreshCell[T]) pass(v *T) *T       { return v }
func (p *goFreshCell[T]) withDefault(v *T) T { before := p.read(); p.replace(v); return before }
func (p *goFreshCell[T]) pair(a, b *T) [2]T  { *a = *b; return [2]T{*a, *b} }
func handwrittenFreshOwners[T any](seed uint64, left, right T) []collectionValue {
	p := &goFreshCell[T]{value: goFreshBox(left)}
	p.replace(goFreshBox(p.read()))
	a := p.read()
	p.replace(goFreshBox(right))
	b := p.read()
	borrowed := p.borrow(goFreshBox(p.read()))
	mutated := p.mutate(goFreshBox(p.read()), left)
	c := p.read()
	passed := p.pass(goFreshBox(p.read()))
	if seed%2 == 0 {
		p.replace(goFreshBox(left))
	} else {
		p.replace(goFreshBox(right))
	}
	d := p.read()
	var picked T
	if seed%2 == 0 {
		picked = p.borrow(goFreshBox(p.read()))
	} else {
		picked = p.borrow(goFreshBox(right))
	}
	before := p.withDefault(goFreshBox(left))
	one := goFreshBox(p.read())
	two := goFreshBox(right)
	pair := p.pair(one, two)
	values := []T{a, b, borrowed, mutated, c, *passed, d, picked, before, p.read(), pair[0], pair[1]}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenFreshProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenFreshOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenFreshOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenFreshOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenFreshOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenFreshOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenFreshOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenFreshOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenFreshOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenFreshOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenFreshOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenFreshOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenFreshOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled owned setter reference type")
	}
}

func handwrittenFreshExercise(seed int64) []int64 {
	p := &goFreshCell[int64]{value: goFreshBox(seed)}
	for i := 0; i < 64; i++ {
		p.replace(goFreshBox(p.read() + 1))
		p.replace(goFreshBox(p.read() + 1))
		p.replace(goFreshBox(p.read() - 1))
	}
	before := p.read()
	p.replace(goFreshBox(p.read() + 3))
	return []int64{before, p.read(), p.writes, *p.value}
}
