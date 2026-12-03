package freestandingcore

type Word uint32

type Pair struct {
	Low  Word
	High Word
}

func combine(values [4]Word) Word {
	return values[0]*3 + values[1]*5 + values[2]*7 + values[3]*11
}

func Result() Word {
	values := [4]Word{2, 3, 5, 7}
	var pair Pair
	pair.Low = combine(values)
	pair.High = 11
	total := uint32(pair.Low + pair.High)
	for index := int32(0); index < 4; index = index + 1 {
		if index == 2 {
			continue
		}
		total += uint32(index + 1)
	}
	switch total & 3 {
	case 0:
		total += 10
	case 1:
		total += 20
	case 2:
		total += 30
	default:
		total += 40
	}
	return Word(total)
}
