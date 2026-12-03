package cppfrontendtest

// Go structs model independent class snapshots and the heterogeneous tuple.
// A saved value receiver is captured before any write, as in a bound method.
func handwrittenNestedValues[T any](left, right T, seed uint64) []collectionValue {
	type cell struct{ state T }
	type pair struct {
		first  cell
		second int64
	}
	type holder struct {
		node struct{ rows [2]cell }
		pair pair
	}
	var p holder
	p.node.rows = [2]cell{{left}, {left}}
	p.pair = pair{cell{left}, 7}
	old := p
	savedReceiver := p.node.rows[0]
	bound := func() T { return savedReceiver.state }
	index := int(seed & 1)
	other := 1 - index
	p.node.rows[index].state = right
	first := p.node.rows[index].state
	p.pair.first.state = right
	paired := p.pair.first.state
	p.node.rows[other].state = right
	p.node.rows[index].state = left
	values := []T{old.node.rows[0].state, old.pair.first.state, bound(), first, paired, p.node.rows[index].state, p.node.rows[other].state, old.node.rows[1].state, p.pair.first.state, left}
	out := make([]collectionValue, len(values))
	for i, v := range values {
		out[i] = collectionToken(v)
	}
	return out
}
func handwrittenNestedProfile(f collectionFixture, seed uint64) []collectionValue {
	v := f.values(seed)
	left, right := v[0].value, v[1].value
	switch f.name {
	case "int8":
		return handwrittenNestedValues(left.(int8), right.(int8), seed)
	case "int16":
		return handwrittenNestedValues(left.(int16), right.(int16), seed)
	case "int32":
		return handwrittenNestedValues(left.(int32), right.(int32), seed)
	case "int64":
		return handwrittenNestedValues(left.(int64), right.(int64), seed)
	case "uint8":
		return handwrittenNestedValues(left.(uint8), right.(uint8), seed)
	case "uint16":
		return handwrittenNestedValues(left.(uint16), right.(uint16), seed)
	case "uint32":
		return handwrittenNestedValues(left.(uint32), right.(uint32), seed)
	case "uint64":
		return handwrittenNestedValues(left.(uint64), right.(uint64), seed)
	case "boolean":
		return handwrittenNestedValues(left.(bool), right.(bool), seed)
	case "float32":
		return handwrittenNestedValues(left.(float32), right.(float32), seed)
	case "float64":
		return handwrittenNestedValues(left.(float64), right.(float64), seed)
	case "string":
		return handwrittenNestedValues(left.(string), right.(string), seed)
	default:
		panic("unhandled nested setter oracle type")
	}
}

type goNestedCell struct{ state int64 }

func (p goNestedCell) read() int64      { return p.state }
func (p *goNestedCell) set(value int64) { p.state = value }
func handwrittenNestedScalar(n int64) []int64 {
	p := struct {
		rows  [2]goNestedCell
		other struct{ cell goNestedCell }
	}{}
	p.rows = [2]goNestedCell{{n}, {n + 1}}
	p.other.cell = goNestedCell{n + 2}
	old := p
	bound := p.rows[0].read
	p.rows[0].set(p.rows[0].read() + 3)
	first := p.rows[0].read()
	p.other.cell.set(p.other.cell.read() + 1)
	p.rows[1].set(p.rows[1].read() - 2)
	return []int64{old.rows[0].read(), bound(), first, p.other.cell.read(), p.rows[1].read(), old.other.cell.read(), p.rows[0].read(), old.rows[1].read()}
}
