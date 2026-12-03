package handlefixture

type Counter struct {
	Value int32
}

func NewCounter(initial int32) *Counter {
	result := new(Counter)
	result.Value = initial
	return result
}

func (counter *Counter) Add(delta int32) int32 {
	counter.Value = counter.Value + delta
	return counter.Value
}

func (counter *Counter) Reset() {
	counter.Value = int32(0)
}

func SameReference(actual *Counter, expected *Counter) bool {
	switch actual {
	case expected:
		return true
	default:
		return false
	}
}

func NilPointer(value *Counter) bool {
	switch value {
	case nil:
		return true
	default:
		return false
	}
}

func Result() int32 {
	counter := NewCounter(int32(3))
	distinct := NewCounter(int32(3))
	if !SameReference(counter, counter) || SameReference(counter, distinct) || NilPointer(counter) || !NilPointer(nil) {
		return int32(0)
	}
	first := counter.Add(int32(4))
	counter.Reset()
	second := counter.Add(int32(5))
	return first*int32(10) + second
}
