package main

import (
	"fmt"
	"os"
	"strings"
)

func probe(tag, value uint32) uint32 { fmt.Println(tag); return value }
func main() {
	var mode uint32
	if _, err := fmt.Scan(&mode); err != nil {
		os.Exit(90)
	}
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "index out of range") {
			os.Exit(88)
		}
	}()
	a := [2]uint32{7, 82}
	switch mode {
	case 0:
		a[probe(3, 2)] += probe(4, 7)
	case 1:
		a[probe(3, 2)] -= probe(4, 7)
	case 2:
		a[probe(3, 2)] *= probe(4, 7)
	case 3:
		a[probe(3, 2)] /= probe(4, 7)
	case 4:
		a[probe(3, 2)] %= probe(4, 7)
	case 5:
		a[probe(3, 2)] &= probe(4, 7)
	case 6:
		a[probe(3, 2)] |= probe(4, 7)
	case 7:
		a[probe(3, 2)] ^= probe(4, 7)
	case 8:
		a[probe(3, 2)] &^= probe(4, 7)
	case 9:
		a[probe(3, 2)] <<= probe(4, 7)
	case 10:
		a[probe(3, 2)] >>= probe(4, 7)
	case 11:
		a[probe(3, 2)]++
	case 12:
		a[probe(3, 2)]--
	}
}
