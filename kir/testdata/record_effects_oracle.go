package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

type props struct{ a, z uint32 }

func record(a, b uint32)        { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func mark(tag uint32) uint32    { record(tag, 1); return state }
func makeRecord() props         { return props{z: mark(1), a: mark(2)} }
func consume(p props, v uint32) { record(p.a, v) }
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	switch mode {
	case 0:
		p := makeRecord()
		record(p.a, p.z)
	case 1:
		record(makeRecord().a, mark(3))
	case 2:
		consume(makeRecord(), mark(3))
	case 3:
		if makeRecord() == makeRecord() {
			record(7, 8)
		}
	case 4:
		p := makeRecord()
		p.a += mark(3)
		record(p.a, p.z)
	case 5:
		p := struct {
			tag   uint32
			child props
		}{tag: mark(3), child: makeRecord()}
		record(p.child.z, mark(4))
	case 6:
		_ = makeRecord()
	case 7:
		p := makeRecord()
		saved := p
		p.a += mark(3)
		record(saved.a, p.a)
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
