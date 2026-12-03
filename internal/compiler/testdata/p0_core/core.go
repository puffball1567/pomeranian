package core

type Score int32

type Pair struct {
	Left  int32
	Right uint16
}

const Base int32 = 7

var Seed int32 = 3
var Counter int32 = 0

func (p Pair) Sum(extra int32) int32 {
	return p.Left + int32(p.Right) + extra
}

func swap(a, b int32) (int32, int32) {
	return b, a
}

func nextIndex() int32 {
	result := Counter
	Counter = Counter + int32(1)
	return result
}

func currentCounter() int32 {
	return Counter
}

func touch(value int32) {
	Counter = Counter + value
}

func named(value int32) (doubled int32) {
	doubled = value * int32(2)
	return
}

func Result() int32 {
	touch(int32(0))
	var p Pair
	p.Left = Base
	p.Right = uint16(5)
	copyPair := p
	copyPair.Left = int32(99)
	var metadata struct {
		Code int32
	}
	metadata.Code = named(int32(0))

	var values [3]int32
	values[0] = p.Sum(1)
	values[1] = int32(Score(4))
	values[2] = Seed
	values[nextIndex()], values[nextIndex()] = currentCounter(), currentCounter()
	Counter = int32(0)
	values[nextIndex()] += int32(1)
	Counter = int32(0)
	values[nextIndex()]++
	values[1]--
	copiedValues := values
	copiedValues[0] = int32(99)

	x, y := swap(values[0], values[1])
	var first, second int32 = swap(int32(0), int32(0))
	total := int32(0)
	for i := int32(0); i < int32(3); i = i + int32(1) {
		if i == int32(1) {
			continue
		}
		total = total + values[i]
	}
	for stop := int32(0); stop < int32(3); stop = stop + int32(1) {
		if stop == int32(1) {
			break
		}
		total += int32(1)
	}
	if z := x + y; z > int32(10) {
		total = total + z
	} else {
		total = total - z
	}
	if p.Left == int32(7) && p.Right == uint16(5) {
		total = total + int32(5)
	}
	return total + Counter + metadata.Code + first + second
}
