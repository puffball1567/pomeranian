package cppfrontendtest

// Independent Go closures retain and borrow the same receiver at every level.
func handwrittenBorrowedOwners[T any](left, right T) []collectionValue {
	source := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	owner := source
	source = nil
	before := func(v T) T { old := owner.read(); *owner.owner.value = v; return old }
	alias := before
	call := func(v T) T { return alias(v) }
	a, b, c := call(right), before(left), call(left)
	nested := func(v T) T { return call(v) }
	d, e := nested(right), call(left)
	pair := func(v T) [2]T { return [2]T{before(v), alias(left)} }
	p := pair(right)
	defaultOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	method := func(v T) T { old := defaultOwner.read(); *defaultOwner.owner.value = v; return old }
	defaults := func(values ...T) T {
		v := left
		if len(values) > 0 {
			v = values[0]
		}
		return method(v)
	}
	h, i := defaults(), defaults(right)
	genericOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	genericMethod := func(v, tag T) T { *genericOwner.owner.value = v; return tag }
	generic := func(v T) T { return genericMethod(v, left) }
	j := generic(right)
	restOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	restMethod := func(values ...T) T {
		if len(values) > 0 {
			*restOwner.owner.value = values[len(values)-1]
		}
		return restOwner.read()
	}
	rest := func(values ...T) T { return restMethod(values...) }
	k, l, m := rest(left, right), rest([]T{left}...), rest()
	readOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	readMethod := readOwner.read
	read := func() T { return readMethod() }
	n := read()
	nested(right)
	o := before(left)
	values := []T{a, b, c, d, e, p[0], p[1], h, i, j, k, l, m, n, o}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}

func handwrittenBorrowedOwnerProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenBorrowedOwners(left.(int8), right.(int8))
	case "int16":
		return handwrittenBorrowedOwners(left.(int16), right.(int16))
	case "int32":
		return handwrittenBorrowedOwners(left.(int32), right.(int32))
	case "int64":
		return handwrittenBorrowedOwners(left.(int64), right.(int64))
	case "uint8":
		return handwrittenBorrowedOwners(left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenBorrowedOwners(left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenBorrowedOwners(left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenBorrowedOwners(left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenBorrowedOwners(left.(bool), right.(bool))
	case "float32":
		return handwrittenBorrowedOwners(left.(float32), right.(float32))
	case "float64":
		return handwrittenBorrowedOwners(left.(float64), right.(float64))
	case "string":
		return handwrittenBorrowedOwners(left.(string), right.(string))
	default:
		panic("unhandled borrowed owner payload")
	}
}

func handwrittenBorrowedOwnerExercise(seed int64) []int64 {
	owner := &goFieldCell[int64]{owner: makeGoFieldBox(seed)}
	update := func(n int64) [3]int64 {
		old := owner.read()
		*owner.owner.value = n
		owner.writes++
		return [3]int64{old, owner.read(), owner.writes}
	}
	call := func(n int64) [3]int64 { return update(n) }
	alias := call
	nested := func(n int64) [3]int64 { return call(n) }
	value := seed
	for i := 0; i < 64; i++ {
		value = call(value + 1)[1]
		value = alias(value + 1)[1]
		value = nested(value - 1)[1]
	}
	before := value
	last := nested(value + 3)
	return []int64{before, last[0], last[1], last[2]}
}
