package freestandingdirectclocals

type Acc int32

func step(value Acc) Acc {
	return value*3 + 1
}

func Result() int32 {
	var result Acc
	next := step(4)
	result = next + 2
	return int32(result)
}
