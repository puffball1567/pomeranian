package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func record(a, b uint32)             { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32 { record(tag, 1); return value }

type row struct{ values [2]uint32 }
type props struct{ rows [2]row }

func makeProps(seed uint32) props {
	var p props
	p.rows[seed&1].values[(seed>>1)&1] = seed
	probe(4, seed)
	return p
}
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	i, j := seed&1, (seed>>1)&1
	var p props
	p.rows[i].values[j] = seed
	switch mode {
	case 0:
		p.rows[probe(1, i)].values[probe(2, j)] += probe(3, 3)
	case 1:
		p.rows[probe(1, i)].values[probe(2, j)] -= probe(3, 3)
	case 2:
		p.rows[probe(1, i)].values[probe(2, j)] *= probe(3, 3)
	case 3:
		p.rows[probe(1, i)].values[probe(2, j)] /= probe(3, 3)
	case 4:
		p.rows[probe(1, i)].values[probe(2, j)] %= probe(3, 3)
	case 5:
		p.rows[probe(1, i)].values[probe(2, j)] &= probe(3, 3)
	case 6:
		p.rows[probe(1, i)].values[probe(2, j)] |= probe(3, 3)
	case 7:
		p.rows[probe(1, i)].values[probe(2, j)] ^= probe(3, 3)
	case 8:
		p.rows[probe(1, i)].values[probe(2, j)] &^= probe(3, 3)
	case 9:
		p.rows[probe(1, i)].values[probe(2, j)] <<= probe(3, 3)
	case 10:
		p.rows[probe(1, i)].values[probe(2, j)] >>= probe(3, 3)
	case 11:
		p.rows[probe(1, i)].values[probe(2, j)]++
	case 12:
		p.rows[probe(1, i)].values[probe(2, j)]--
	case 13:
		p.rows[probe(1, i)].values[probe(2, j)] = probe(3, seed)
	case 14:
		record(makeProps(seed).rows[probe(1, i)].values[probe(2, j)], seed)
		return state
	}
	record(p.rows[i].values[j], seed)
	return state
}
func report(v uint32) { fmt.Println(v, trace, count) }
func main() {
	report(evaluate(7, 2))
	in := bufio.NewReader(os.Stdin)
	for {
		var s, m uint32
		if _, err := fmt.Fscan(in, &s, &m); err != nil {
			return
		}
		report(evaluate(s, m))
	}
}
