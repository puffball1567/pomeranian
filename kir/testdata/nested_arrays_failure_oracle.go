package main

import "fmt"

func probe(tag, value int) int { fmt.Println(tag); return value }
func main() {
	var mode int
	if _, err := fmt.Scan(&mode); err != nil {
		panic(err)
	}
	defer func() {
		if recover() == nil {
			panic("missing bounds panic")
		}
	}()
	if mode < 6 {
		var a [2][2]int
		i, j := 0, 0
		if mode/3 == 0 {
			i = 2
		} else {
			j = 2
		}
		switch mode % 3 {
		case 0:
			_ = a[probe(1, i)][probe(2, j)]
		case 1:
			a[probe(1, i)][probe(2, j)] = probe(4, 7)
		case 2:
			a[probe(1, i)][probe(2, j)] += probe(4, 7)
		}
	} else {
		var a [2][2][2]int
		indices := [3]int{}
		indices[(mode-6)/3] = 2
		switch mode % 3 {
		case 0:
			_ = a[probe(1, indices[0])][probe(2, indices[1])][probe(3, indices[2])]
		case 1:
			a[probe(1, indices[0])][probe(2, indices[1])][probe(3, indices[2])] = probe(4, 7)
		case 2:
			a[probe(1, indices[0])][probe(2, indices[1])][probe(3, indices[2])] += probe(4, 7)
		}
	}
}
