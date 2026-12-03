package cppfrontendtest

// Pointer-held Go receivers and ordinary ordered argument evaluation model
// the source independently of KIR's private capture-parameter layout.
func handwrittenCapturedSnapshots[T any](left, right T) []collectionValue {
	owner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	before := func(v T) T { old := owner.read(); *owner.owner.value = v; return old }
	simple := func(v T) T { return before(v) }
	a := simple(simple(right))
	b := before(right)
	prefix := func(v T) [2]T { return [2]T{left, before(v)} }
	pair := prefix(simple(left))
	otherOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	other := func(v T) T { old := otherOwner.read(); *otherOwner.owner.value = v; return old }
	multi := func(v T) [2]T { return [2]T{before(v), other(v)} }
	both := multi(simple(left))
	g := simple(other(left))
	prefix(simple(left))
	h := before(left)
	observeOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	observeMethod := func(out *goFieldBox[T], v T) T { *out.value = v; return observeOwner.read() }
	observe := func(out *goFieldBox[T], v T) T { return observeMethod(out, v) }
	out := makeGoFieldBox(left)
	i := observe(&out, simple(right))
	j := *out.value
	adoptOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	adoptMethod := func(v *goFieldBox[T], n T) T { adoptOwner.owner = *v; *v = goFieldBox[T]{}; return n }
	adopt := func(v *goFieldBox[T], n T) T { return adoptMethod(v, n) }
	incoming := makeGoFieldBox(left)
	k := adopt(&incoming, simple(left))
	genericOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	genericMethod := func(v, tag T) T { *genericOwner.owner.value = v; return tag }
	generic := func(v T) T { return genericMethod(v, left) }
	l := generic(simple(right))
	restOwner := &goFieldCell[T]{owner: makeGoFieldBox(right)}
	restMethod := func(xs ...T) T {
		if len(xs) > 0 {
			*restOwner.owner.value = xs[len(xs)-1]
		}
		return restOwner.read()
	}
	rest := func(xs ...T) T { return restMethod(xs...) }
	m := rest(simple(left), simple(right))
	produceOwner := &goFieldCell[T]{owner: makeGoFieldBox(left)}
	produceMethod := func(v T) goFieldBox[T] { *produceOwner.owner.value = v; return makeGoFieldBox(v) }
	produce := func(v T) goFieldBox[T] { return produceMethod(v) }
	held := produce(simple(left))
	n := *held.value
	defaulted := func() T { v := before(right); return before(v) }
	o := defaulted()
	prefixDefault := func() [2]T { v := before(left); return [2]T{left, before(v)} }
	last := prefixDefault()
	r := before(right)
	values := []T{a, b, pair[0], pair[1], both[0], both[1], g, h, i, j, k, l, m, n, o, last[0], last[1], r}
	result := make([]collectionValue, len(values))
	for i, v := range values {
		result[i] = collectionToken(v)
	}
	return result
}

func handwrittenCapturedSnapshotProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenCapturedSnapshots(left.(int8), right.(int8))
	case "int16":
		return handwrittenCapturedSnapshots(left.(int16), right.(int16))
	case "int32":
		return handwrittenCapturedSnapshots(left.(int32), right.(int32))
	case "int64":
		return handwrittenCapturedSnapshots(left.(int64), right.(int64))
	case "uint8":
		return handwrittenCapturedSnapshots(left.(uint8), right.(uint8))
	case "uint16":
		return handwrittenCapturedSnapshots(left.(uint16), right.(uint16))
	case "uint32":
		return handwrittenCapturedSnapshots(left.(uint32), right.(uint32))
	case "uint64":
		return handwrittenCapturedSnapshots(left.(uint64), right.(uint64))
	case "boolean":
		return handwrittenCapturedSnapshots(left.(bool), right.(bool))
	case "float32":
		return handwrittenCapturedSnapshots(left.(float32), right.(float32))
	case "float64":
		return handwrittenCapturedSnapshots(left.(float64), right.(float64))
	case "string":
		return handwrittenCapturedSnapshots(left.(string), right.(string))
	default:
		panic("unhandled capture snapshot payload")
	}
}

func handwrittenCapturedSnapshotExercise(seed int64) []int64 {
	owner := &goFieldCell[int64]{owner: makeGoFieldBox(seed)}
	before := func(n int64) int64 { old := owner.read(); *owner.owner.value = n; owner.writes++; return old }
	base := int64(0)
	call := func(n int64) int64 { return before(n) + base }
	nested := func(n int64) int64 { return call(n) }
	n := seed
	for i := 0; i < 64; i++ {
		n = nested(call(n + 1))
		n = call(nested(n + 2))
		n = nested(nested(n - 1))
	}
	old := call(n + 3)
	return []int64{n, old, call(seed), call(seed + 7)}
}
