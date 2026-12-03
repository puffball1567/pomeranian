package main

import (
	"fmt"
	"os"
)

type row struct{ values [2]uint32 }
type props struct{ rows [2]row }

func probe(tag, value uint32) uint32 { fmt.Println(tag); return value }
func makeProps() props               { probe(4, 0); return props{} }
func main() {
	var mode uint32
	if _, err := fmt.Scan(&mode); err != nil {
		os.Exit(90)
	}
	defer func() {
		if recover() == nil {
			os.Exit(91)
		}
	}()
	var p props
	var i, j uint32
	if mode/15 == 0 || mode == 30 {
		i = 2
	} else {
		j = 2
	}
	if mode >= 30 {
		_ = makeProps().rows[probe(1, i)].values[probe(2, j)]
		return
	}
	switch mode % 15 {
	case 0:
		_ = p.rows[probe(1, i)].values[probe(2, j)]
	case 1:
		p.rows[probe(1, i)].values[probe(2, j)] = probe(3, 3)
	case 2:
		p.rows[probe(1, i)].values[probe(2, j)] += probe(3, 3)
	case 3:
		p.rows[probe(1, i)].values[probe(2, j)] -= probe(3, 3)
	case 4:
		p.rows[probe(1, i)].values[probe(2, j)] *= probe(3, 3)
	case 5:
		p.rows[probe(1, i)].values[probe(2, j)] /= probe(3, 3)
	case 6:
		p.rows[probe(1, i)].values[probe(2, j)] %= probe(3, 3)
	case 7:
		p.rows[probe(1, i)].values[probe(2, j)] &= probe(3, 3)
	case 8:
		p.rows[probe(1, i)].values[probe(2, j)] |= probe(3, 3)
	case 9:
		p.rows[probe(1, i)].values[probe(2, j)] ^= probe(3, 3)
	case 10:
		p.rows[probe(1, i)].values[probe(2, j)] &^= probe(3, 3)
	case 11:
		p.rows[probe(1, i)].values[probe(2, j)] <<= probe(3, 3)
	case 12:
		p.rows[probe(1, i)].values[probe(2, j)] >>= probe(3, 3)
	case 13:
		p.rows[probe(1, i)].values[probe(2, j)]++
	case 14:
		p.rows[probe(1, i)].values[probe(2, j)]--
	}
}
