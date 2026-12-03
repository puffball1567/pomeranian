package main

import (
	"fmt"
	"os"
	"strings"
)

func probe(tag, value uint32) uint32 { fmt.Println(tag); return value }
func callback(a, b uint32) uint32    { probe(4, a); return a ^ b }
func main() {
	var mode uint32
	fmt.Scan(&mode)
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "integer divide by zero") {
			os.Exit(92)
		}
	}()
	switch mode {
	case 0:
		_ = min(probe(1, 1)/probe(2, 0), probe(3, 3))
	case 1:
		_ = max(probe(3, 3), probe(1, 1)/probe(2, 0))
	case 2:
		callback(min(probe(1, 1)/probe(2, 0), probe(3, 3)), probe(5, 5))
	case 3:
		_ = min(callback(probe(1, 1)/probe(2, 0), probe(3, 3)), probe(5, 5))
	case 4:
		_ = min(probe(1, 1)/probe(2, 0)+min(probe(3, 3), probe(4, 4)), probe(5, 5))
	case 5:
		_ = min(min(probe(1, 1)/probe(2, 0), probe(3, 3)), probe(5, 5))
	}
}
