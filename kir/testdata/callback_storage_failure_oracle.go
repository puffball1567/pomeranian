package main

import (
	"fmt"
	"os"
	"strings"
)

type callbackType func(uint32, uint32) uint32
type row struct{ callback callbackType }
type storage struct{ rows [2]row }

func probe(tag, value uint32) uint32   { fmt.Println(tag); return value }
func callback(a, b uint32) uint32      { probe(4, a); return a ^ b }
func selectFn(tag uint32) callbackType { probe(tag, 0); return callback }
func makeStorage() storage             { return storage{[2]row{{selectFn(1)}, {selectFn(2)}}} }
func main() {
	var mode uint32
	fmt.Scan(&mode)
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "index out of range") {
			os.Exit(92)
		}
	}()
	switch mode {
	case 0:
		data := makeStorage()
		data.rows[probe(3, 2)].callback(probe(5, 1), probe(6, 7))
	case 1:
		fs := [2]callbackType{selectFn(1), selectFn(2)}
		fs[probe(3, 2)](probe(5, 1), probe(6, 7))
	case 2:
		data := makeStorage()
		data.rows[probe(3, 2)].callback = selectFn(4)
	case 3:
		fs := [2]callbackType{selectFn(1), selectFn(2)}
		fs[probe(3, 2)] = selectFn(4)
	case 4:
		makeStorage().rows[probe(3, 2)].callback(probe(5, 1), probe(6, 7))
	}
}
