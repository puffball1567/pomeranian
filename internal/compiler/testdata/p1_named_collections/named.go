package namedcollections

type Bytes []byte
type Scores map[string]int32

func NewBytes() Bytes {
	return make(Bytes, 3, 5)
}

func ClearBytes(values Bytes) {
	clear(values)
}

func CopyByte(values Bytes) byte {
	return values[0]
}

func NewScores() Scores {
	return make(Scores, 2)
}

func Lookup(values Scores, key string) (int32, bool) {
	value, ok := values[key]
	return value, ok
}

func RangeChecksum(values Scores) int32 {
	total := int32(0)
	for _, value := range values {
		total += value
	}
	return total
}

func ClearScores(values Scores) {
	clear(values)
}

func CopyScore(values Scores) int32 {
	return values["left"]
}

func NilKinds() int32 {
	var bytes Bytes
	var scores Scores
	result := int32(0)
	switch bytes {
	case nil:
		result += int32(1)
	}
	switch scores {
	case nil:
		result += int32(2)
	}
	clear(bytes)
	clear(scores)
	if bytes == nil && scores == nil {
		result += int32(4)
	}
	return result
}

func Result() int64 {
	bytes := NewBytes()
	bytes[0] = byte(3)
	bytes[1] = byte(4)
	bytes[2] = byte(5)
	if CopyByte(bytes) != byte(3) {
		return int64(1)
	}
	bytesAlias := bytes
	ClearBytes(bytesAlias)
	if len(bytes) != 3 || cap(bytes) != 5 || bytes[0] != byte(0) || bytes[1] != byte(0) || bytes[2] != byte(0) {
		return int64(2)
	}
	bytes = nil
	if bytes != nil || bytesAlias == nil || len(bytesAlias) != 3 {
		return int64(3)
	}

	scores := NewScores()
	scores["left"] = int32(4)
	scores["right"] = int32(5)
	value, ok := Lookup(scores, "right")
	if !ok || value != int32(5) || RangeChecksum(scores) != int32(9) || CopyScore(scores) != int32(4) {
		return int64(4)
	}
	scoresAlias := scores
	ClearScores(scoresAlias)
	if len(scores) != 0 {
		return int64(5)
	}
	scores = nil
	if scores != nil || scoresAlias == nil || len(scoresAlias) != 0 {
		return int64(6)
	}
	if NilKinds() != int32(7) {
		return int64(7)
	}
	return int64(20260902)
}
