package main

import (
	"bufio"
	"fmt"
	"os"
)

type callbackType func(uint32, uint32) uint32
type row struct{ callback callbackType }
type storage struct{ rows [2]row }

var state, trace, count uint32

func record(a, b uint32)             { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32 { record(tag, 1); return value }
func callback(a, b uint32) uint32    { probe(4, a); return a ^ b }
func maybe(tag, value uint32) callbackType {
	probe(tag, 0)
	if value&1 == 0 {
		return nil
	}
	return callback
}
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		f := maybe(1, seed)
		if f == nil {
			probe(2, 0)
		} else {
			record(f(probe(3, seed), probe(5, 7)), seed)
		}
	case 1:
		if maybe(1, seed) == nil || maybe(2, seed+1) == nil {
			probe(7, 0)
		} else {
			probe(8, 0)
		}
	case 2:
		if maybe(1, seed) == nil && maybe(2, seed) == nil {
			probe(7, 0)
		} else {
			probe(8, 0)
		}
	case 3:
		if (maybe(1, seed) == nil) == (maybe(2, seed) == nil) {
			probe(7, 0)
		} else {
			probe(8, 0)
		}
	case 4:
		data := storage{[2]row{{nil}, {maybe(1, seed)}}}
		if data.rows[probe(2, 1)].callback == nil {
			probe(7, 0)
		} else {
			probe(8, 0)
		}
		data.rows[probe(2, 1)].callback = nil
	case 5:
		var f callbackType
		if f == nil {
			probe(7, 0)
		}
		f = maybe(1, seed)
		f = nil
		if f == nil {
			probe(8, 0)
		}
	}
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
