package main

import (
	"fmt"
	"os"
	"strings"
)

type callbackType func(uint32, uint32) uint32

func probe(tag, value uint32) uint32        { fmt.Println(tag); return value }
func factory() callbackType                 { probe(3, 0); return nil }
func callback(a, b uint32) uint32           { probe(4, a); return a ^ b }
func logicalTarget(a bool, b uint32) uint32 { return b }
func main() {
	var mode uint32
	fmt.Scan(&mode)
	defer func() {
		r := recover()
		want := "invalid memory address"
		if mode >= 3 {
			want = "integer divide by zero"
		}
		if mode == 7 {
			want = "index out of range"
		}
		if mode == 8 {
			want = "negative shift amount"
		}
		if r == nil || !strings.Contains(fmt.Sprint(r), want) {
			os.Exit(92)
		}
	}()
	var f callbackType
	switch mode {
	case 0:
		f(probe(1, 1), probe(2, 2))
	case 1:
		factory()(probe(1, 1), probe(2, 2))
	case 2:
		var fs [1]callbackType
		fs[probe(3, 0)](probe(1, 1), probe(2, 2))
	case 3:
		f(probe(1, 1)/probe(2, 0), probe(4, 4))
	case 4:
		factory()(probe(4, 4), probe(1, 1)/probe(2, 0))
	case 5:
		callback(probe(1, 1)/probe(2, 0), probe(4, 4))
	case 6:
		logicalTarget(probe(1, 1)/probe(2, 0) == 0 || true, probe(4, 4))
	case 7:
		var numbers [1]uint32
		f(numbers[probe(1, 2)], probe(4, 4))
	case 8:
		f(probe(1, 1)<<int32(probe(2, ^uint32(0))), probe(4, 4))
	case 9:
		f(callback(probe(1, 1)/probe(2, 0), probe(4, 4)), probe(5, 5))
	}
}
