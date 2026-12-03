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

func record(a, b uint32)               { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32   { record(tag, 1); return value }
func callback(a, b uint32) uint32      { probe(4, a); return a ^ b }
func selectFn(tag uint32) callbackType { probe(tag, 0); return callback }
func makeStorage() storage             { return storage{[2]row{{selectFn(1)}, {selectFn(2)}}} }
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		p := struct {
			callback callbackType
			value    uint32
		}{selectFn(1), probe(2, seed)}
		record(p.callback(probe(5, seed), probe(6, 7)), seed)
	case 1:
		fs := [2]callbackType{selectFn(1), selectFn(2)}
		record(fs[probe(3, 0)](probe(5, seed), probe(6, 7)), seed)
	case 2:
		data := makeStorage()
		record(data.rows[probe(3, 0)].callback(probe(5, seed), probe(6, 7)), seed)
	case 3:
		p := struct {
			callback callbackType
			value    uint32
		}{selectFn(1), probe(2, seed)}
		saved := p.callback
		p.callback = selectFn(4)
		record(saved(probe(5, seed), probe(6, 7))+p.callback(probe(5, seed), probe(6, 7)), seed)
	case 4:
		fs := [2]callbackType{selectFn(1), selectFn(2)}
		fs[probe(3, 0)] = selectFn(4)
		record(fs[probe(3, 0)](probe(5, seed), probe(6, 7)), seed)
	case 5:
		data := makeStorage()
		data.rows[probe(3, 0)].callback = selectFn(4)
		record(data.rows[0].callback(probe(5, seed), probe(6, 7)), seed)
	case 6:
		record(makeStorage().rows[probe(3, 0)].callback(probe(5, seed), probe(6, 7)), seed)
	case 7:
		data := makeStorage()
		saved := data
		data.rows[probe(3, 0)].callback = selectFn(4)
		record(saved.rows[0].callback(probe(5, seed), probe(6, 7)), seed)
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
