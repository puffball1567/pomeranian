package cppfrontendtest

// Go closures model one receiver captured per binding. Aliases reuse the same
// receiver; explicit adoption clears the transferred source Box slot.
func handwrittenBoundOwners[T any](seed uint64, left, right T) []collectionValue {
	source := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	captured := source
	source = nil
	read := captured.read
	observed := read()
	writeOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	write := func(v T) T { *writeOwner.owner.value = v; return writeOwner.read() }
	alias := write
	w0 := write(left)
	w1 := alias(right)
	beforeOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	before := func(v T) T { old := beforeOwner.read(); *beforeOwner.owner.value = v; return old }
	b0 := before(left)
	b1 := before(right)
	resourceOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	resource := func(v *goFieldBox[T], n T) [2]T {
		old := resourceOwner.read()
		*v.value = n
		*resourceOwner.owner.value = *v.value
		return [2]T{old, resourceOwner.read()}
	}
	value := makeGoFieldBox(left)
	r := resource(&value, right)
	mutated := *value.value
	adoptOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	adopt := func(v *goFieldBox[T], n T) [2]T {
		old := adoptOwner.read()
		adoptOwner.owner = *v
		*v = goFieldBox[T]{}
		return [2]T{old, adoptOwner.read()}
	}
	incoming := makeGoFieldBox(right)
	a0 := adopt(&incoming, left)
	next := makeGoFieldBox(left)
	a1 := adopt(&next, right)
	held := makeGoFieldBox(left)
	{
		owner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
		clone := func(v T) goFieldBox[T] { return makeGoFieldBox(owner.read()) }
		held = clone(left)
	}
	defaultOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	defaults := func(values ...T) T {
		v := defaultOwner.read()
		if len(values) > 0 {
			v = values[0]
		}
		*defaultOwner.owner.value = v
		return defaultOwner.read()
	}
	d0 := defaults()
	d1 := defaults(left)
	d2 := defaults()
	genericOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	generic := func(v, result T) T { *genericOwner.owner.value = v; return result }
	g0 := generic(right, left)
	g1 := generic(left, right)
	restOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	rest := func(values ...T) T {
		if len(values) > 0 {
			*restOwner.owner.value = values[len(values)-1]
		}
		return restOwner.read()
	}
	z0 := rest(right, left)
	z1 := rest([]T{right}...)
	z2 := rest()
	items := []goFieldBox[T]{makeGoFieldBox(left)}
	array := func(v T) T { *items[0].value = v; return *items[0].value }
	x0 := array(right)
	x1 := array(left)
	values := []T{observed, w0, w1, b0, b1, r[0], r[1], mutated, a0[0], a0[1], a1[0], a1[1], *held.value, d0, d1, d2, g0, g1, z0, z1, z2, x0, x1}
	result := make([]collectionValue, len(values))
	for i, v := range values {
		result[i] = collectionToken(v)
	}
	return result
}
func handwrittenBoundOwnerProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenBoundOwners(seed, left.(int8), right.(int8))
	case "int16":
		return handwrittenBoundOwners(seed, left.(int16), right.(int16))
	case "int32":
		return handwrittenBoundOwners(seed, left.(int32), right.(int32))
	case "int64":
		return handwrittenBoundOwners(seed, left.(int64), right.(int64))
	case "uint8":
		return handwrittenBoundOwners(seed, left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenBoundOwners(seed, left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenBoundOwners(seed, left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenBoundOwners(seed, left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenBoundOwners(seed, left.(bool), right.(bool))
	case "float32":
		return handwrittenBoundOwners(seed, left.(float32), right.(float32))
	case "float64":
		return handwrittenBoundOwners(seed, left.(float64), right.(float64))
	case "string":
		return handwrittenBoundOwners(seed, left.(string), right.(string))
	default:
		panic("unhandled bound owner payload type")
	}
}

func handwrittenBoundOwnerExercise(seed int64) []int64 {
	owner := &goFieldCell[int64]{owner: makeGoFieldBox(seed)}
	update := func(n int64) [3]int64 {
		old := owner.read()
		*owner.owner.value = n
		owner.writes++
		return [3]int64{old, owner.read(), owner.writes}
	}
	alias := update
	value := seed
	for i := 0; i < 64; i++ {
		value = update(value + 1)[1]
		value = alias(value + 1)[1]
		value = update(value - 1)[1]
	}
	before := value
	last := alias(value + 3)
	return []int64{before, last[0], last[1], last[2]}
}
