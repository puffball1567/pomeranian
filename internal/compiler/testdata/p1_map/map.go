package mapfixture

func NewValues() map[int32]uint32 {
	result := make(map[int32]uint32, 2)
	result[int32(1)] = uint32(4)
	return result
}

func Put(values map[int32]uint32, key int32, value uint32) {
	values[key] = value
}

func CopyRead(values map[int32]uint32) uint32 {
	return values[int32(1)]
}

func Consume(values map[int32]uint32) uint32 {
	return values[int32(1)]
}

func Lookup(values map[int32]uint32, key int32) (uint32, bool) {
	value, ok := values[key]
	return value, ok
}

func Delete(values map[int32]uint32, key int32) {
	delete(values, key)
}

func Clear(values map[int32]uint32) {
	clear(values)
}

func NilWrite() {
	var values map[int32]uint32
	values[int32(1)] = uint32(1)
}

func NegativeMake(size int32) uint32 {
	return uint32(len(make(map[int32]uint32, size)))
}

func NewScores() map[string]float64 {
	result := make(map[string]float64)
	result["hot"] = float64(8)
	return result
}

func Score(values map[string]float64) uint32 {
	return uint32(values["hot"])
}

func RangeChecksum(values map[int32]uint32) uint32 {
	var total uint32
	var count uint32
	for key, value := range values {
		total = total + uint32(key)*value
		count = count + uint32(1)
	}
	return total*uint32(10) + count
}

func RangeKeys(values map[int32]uint32) uint32 {
	var total uint32
	for key := range values {
		total = total + uint32(key)
	}
	return total
}

func RangeValues(values map[int32]uint32) uint32 {
	var total uint32
	for _, value := range values {
		total = total + value
	}
	return total
}

func RangeNil(values map[int32]uint32) uint32 {
	var count uint32
	for range values {
		count = count + uint32(1)
	}
	return count
}

func RangeAssign(values map[int32]uint32) uint32 {
	var key int32
	var value uint32
	var total uint32
	for key, value = range values {
		total = total + uint32(key)*value
	}
	return total
}

func NilSwitch() uint32 {
	var values map[int32]uint32
	switch values {
	case nil:
		return uint32(1)
	default:
		return uint32(0)
	}
}

func ArrayLookup(values map[[2]byte]uint32, key [2]byte) uint32 {
	return values[key]
}

func ArrayKeyLookup() uint32 {
	values := make(map[[2]byte]uint32, 2)
	key := [2]byte{1, 2}
	values[key] = uint32(7)
	distinct := key
	distinct[0] = byte(9)
	return ArrayLookup(values, [2]byte{1, 2})*uint32(10) + ArrayLookup(values, distinct)
}

func Result() uint32 {
	var empty map[int32]uint32
	if empty != nil || len(empty) != 0 || empty[int32(9)] != uint32(0) {
		return uint32(0)
	}
	values := NewValues()
	Put(values, int32(2), uint32(3))
	alias := values
	alias[int32(1)] = uint32(6)
	if len(values) != 2 || values[int32(99)] != uint32(0) {
		return uint32(0)
	}
	rangeResult := RangeChecksum(values) + RangeKeys(values) + RangeValues(values) + RangeNil(empty) + RangeAssign(values)
	present, presentOK := Lookup(values, int32(1))
	missing, missingOK := Lookup(values, int32(99))
	Delete(values, int32(2))
	Delete(empty, int32(1))
	if !presentOK || missingOK || missing != uint32(0) || len(values) != 1 {
		return uint32(0)
	}
	cleared := NewValues()
	Clear(cleared)
	Clear(empty)
	if len(cleared) != 0 {
		return uint32(0)
	}
	if NegativeMake(int32(-1)) != uint32(0) {
		return uint32(0)
	}
	transferred := NewValues()
	scores := NewScores()
	return values[int32(1)]*uint32(10) + present + CopyRead(values) + Consume(transferred) + Score(scores) + uint32(len(values)) + rangeResult + NilSwitch() + ArrayKeyLookup()
}
